package benchmark

import (
	"fmt"
	"math"
	"sort"
	"time"

	"aka-gcd-healthcare/internal/dataset"
	"aka-gcd-healthcare/internal/gcd"
)

// Mode menentukan pendekatan algoritma yang dieksekusi saat benchmark.
type Mode string

const (
	ModeIterative Mode = "iterative"
	ModeRecursive Mode = "recursive"
	ModeBoth      Mode = "both"
)

// Request adalah parameter konfigurasi pengujian dari pengguna/API.
type Request struct {
	Mode       Mode             `json:"mode"`
	Scenario   dataset.Scenario `json:"scenario"`
	InputSizes []int            `json:"input_sizes"`
	Trials     int              `json:"trials"`
	Seed       int64            `json:"seed"`
}

// TimingStats menyimpan metrik waktu eksekusi hasil beberapa percobaan (trials).
type TimingStats struct {
	MedianNs       float64 `json:"median_ns"`
	MeanNs         float64 `json:"mean_ns"`
	MinNs          float64 `json:"min_ns"`
	MaxNs          float64 `json:"max_ns"`
	MedianUs       float64 `json:"median_us"`
	MedianMs       float64 `json:"median_ms"`
	AvgPerRecordNs float64 `json:"avg_per_record_ns"`
}

// DataPoint mewakili satu baris hasil benchmark untuk satu ukuran input n.
type DataPoint struct {
	InputSize       int          `json:"input_size"`
	Iterative       *TimingStats `json:"iterative,omitempty"`
	Recursive       *TimingStats `json:"recursive,omitempty"`
	AvgModuloSteps  float64      `json:"avg_modulo_steps"`
	MaxModuloSteps  int          `json:"max_modulo_steps"`
	SpeedupRecVsItr float64      `json:"speedup_rec_vs_itr,omitempty"` // > 1 berarti iteratif lebih cepat
	InnerRepeats    int          `json:"inner_repeats"`
}

// SampleOutput menampilkan contoh konkret hasil penyederhanaan rasio dosis/frekuensi.
type SampleOutput struct {
	Record dataset.Record  `json:"record"`
	Result gcd.RatioResult `json:"result"`
}

// Summary merangkum temuan kunci untuk membantu analisis laporan.
type Summary struct {
	Mode                   Mode             `json:"mode"`
	Scenario               dataset.Scenario `json:"scenario"`
	Trials                 int              `json:"trials"`
	TheoreticalComplexity  string           `json:"theoretical_complexity"`
	FasterAlgorithm        string           `json:"faster_algorithm"`
	AvgSpeedupFactor       float64          `json:"avg_speedup_factor"`
	TotalPoints            int              `json:"total_points"`
	MaxInputSize           int              `json:"max_input_size"`
	ObservationIndonesian  string           `json:"observation_indonesian"`
	ExecutedAt             string           `json:"executed_at"`
}

// Response adalah payload lengkap hasil benchmark yang dikembalikan ke frontend.
type Response struct {
	Summary       Summary        `json:"summary"`
	Points        []DataPoint    `json:"points"`
	SampleOutputs []SampleOutput `json:"sample_outputs"`
}

// Sink mencegah compiler Go menghapus pemanggilan GCD melalui dead-code elimination.
var Sink uint64

// DefaultInputSizes menyediakan ukuran input standar sesuai ketentuan analisis Tugas Besar.
var DefaultInputSizes = []int{1, 10, 50, 100, 500, 1000, 5000, 10000}

const (
	MaxAllowedInputSize = 100000
	MaxAllowedPoints    = 30
	MinInnerOpsTarget   = 2000 // Target operasi minimum per trial agar resolusi timer tetap presisi untuk n kecil
)

// Normalize memvalidasi dan menormalkan Request agar aman dijalankan.
func (r *Request) Normalize() error {
	if r.Mode == "" {
		r.Mode = ModeBoth
	}
	switch r.Mode {
	case ModeIterative, ModeRecursive, ModeBoth:
	default:
		return fmt.Errorf("mode tidak valid %q: gunakan iterative, recursive, atau both", r.Mode)
	}

	if r.Scenario == "" {
		r.Scenario = dataset.ScenarioNormal
	}
	switch r.Scenario {
	case dataset.ScenarioNormal, dataset.ScenarioBest, dataset.ScenarioWorst, dataset.ScenarioDataset:
	default:
		return fmt.Errorf("skenario tidak valid %q: gunakan normal, best, worst, atau dataset", r.Scenario)
	}

	if len(r.InputSizes) == 0 {
		r.InputSizes = append([]int(nil), DefaultInputSizes...)
	}

	// Deduplikasi, validasi batas, dan urutkan menaik
	seen := make(map[int]bool, len(r.InputSizes))
	cleaned := make([]int, 0, len(r.InputSizes))
	for _, n := range r.InputSizes {
		if n <= 0 {
			return fmt.Errorf("input size harus lebih besar dari 0 (ditemukan: %d)", n)
		}
		if n > MaxAllowedInputSize {
			return fmt.Errorf("input size maksimum adalah %d (ditemukan: %d)", MaxAllowedInputSize, n)
		}
		if !seen[n] {
			seen[n] = true
			cleaned = append(cleaned, n)
		}
	}
	if len(cleaned) == 0 {
		return fmt.Errorf("minimal satu input size harus disediakan")
	}
	if len(cleaned) > MaxAllowedPoints {
		return fmt.Errorf("jumlah titik input size maksimum adalah %d", MaxAllowedPoints)
	}
	sort.Ints(cleaned)
	r.InputSizes = cleaned

	if r.Trials <= 0 {
		r.Trials = 5
	}
	if r.Trials > 30 {
		r.Trials = 30
	}
	if r.Seed == 0 {
		r.Seed = 97 // Nomor topik #97
	}
	return nil
}

// Run mengeksekusi pengujian running time sesuai konfigurasi Request.
func Run(req Request, loadedCSV []dataset.Record) (*Response, error) {
	if err := req.Normalize(); err != nil {
		return nil, err
	}

	maxN := req.InputSizes[len(req.InputSizes)-1]
	// Bangkitkan dataset satu kali sebesar maxN agar prefix slice konsisten antar ukuran input.
	fullData := dataset.Generate(req.Scenario, maxN, req.Seed, loadedCSV)

	points := make([]DataPoint, 0, len(req.InputSizes))
	var speedupSum float64
	var speedupCount int

	for _, n := range req.InputSizes {
		slice := fullData[:n]
		innerRepeats := 1
		if n < MinInnerOpsTarget {
			innerRepeats = MinInnerOpsTarget / n
			if innerRepeats < 1 {
				innerRepeats = 1
			}
		}

		// Hitung metrik jumlah langkah modulo secara terpisah agar tidak memengaruhi waktu eksekusi murni.
		avgSteps, maxSteps := measureModuloSteps(slice)

		dp := DataPoint{
			InputSize:      n,
			AvgModuloSteps: round2(avgSteps),
			MaxModuloSteps: maxSteps,
			InnerRepeats:   innerRepeats,
		}

		if req.Mode == ModeIterative || req.Mode == ModeBoth {
			stats := benchmarkBatch(slice, req.Trials, innerRepeats, gcd.GCDIterative)
			dp.Iterative = &stats
		}

		if req.Mode == ModeRecursive || req.Mode == ModeBoth {
			stats := benchmarkBatch(slice, req.Trials, innerRepeats, gcd.GCDRecursive)
			dp.Recursive = &stats
		}

		if dp.Iterative != nil && dp.Recursive != nil && dp.Iterative.MedianNs > 0 {
			ratio := dp.Recursive.MedianNs / dp.Iterative.MedianNs
			dp.SpeedupRecVsItr = round3(ratio)
			speedupSum += ratio
			speedupCount++
		}

		points = append(points, dp)
	}

	// Kumpulkan hingga 10 contoh hasil penyederhanaan rasio dari dataset yang diuji.
	sampleLimit := 10
	if len(fullData) < sampleLimit {
		sampleLimit = len(fullData)
	}
	sampleMethod := "iterative"
	if req.Mode == ModeRecursive {
		sampleMethod = "recursive"
	}
	samples := make([]SampleOutput, 0, sampleLimit)
	for i := 0; i < sampleLimit; i++ {
		rec := fullData[i]
		samples = append(samples, SampleOutput{
			Record: rec,
			Result: gcd.SimplifyRatio(rec.Dosage, rec.Frequency, sampleMethod),
		})
	}

	summary := buildSummary(req, maxN, len(points), speedupSum, speedupCount)
	return &Response{
		Summary:       summary,
		Points:        points,
		SampleOutputs: samples,
	}, nil
}

// benchmarkBatch mengukur running time algoritma fn pada data slice sebanyak trials percobaan.
// Setiap percobaan mengulang batch sebanyak innerRepeats untuk menjaga presisi timer pada n kecil,
// lalu membagi total durasi dengan innerRepeats untuk mendapatkan waktu murni per ukuran input n.
func benchmarkBatch(data []dataset.Record, trials int, innerRepeats int, fn func(a, b int64) uint64) TimingStats {
	// Warmup ringan agar CPU cache dan branch predictor stabil.
	var acc uint64
	for i := range data {
		acc ^= fn(data[i].Dosage, data[i].Frequency)
	}
	Sink = acc

	samplesNs := make([]float64, trials)
	for t := 0; t < trials; t++ {
		var localAcc uint64
		start := time.Now()
		for r := 0; r < innerRepeats; r++ {
			for i := range data {
				localAcc ^= fn(data[i].Dosage, data[i].Frequency)
			}
		}
		elapsed := time.Since(start)
		Sink = localAcc

		samplesNs[t] = float64(elapsed.Nanoseconds()) / float64(innerRepeats)
	}

	sort.Float64s(samplesNs)

	var sum float64
	for _, v := range samplesNs {
		sum += v
	}
	mean := sum / float64(len(samplesNs))

	var median float64
	mid := len(samplesNs) / 2
	if len(samplesNs)%2 == 0 {
		median = (samplesNs[mid-1] + samplesNs[mid]) / 2
	} else {
		median = samplesNs[mid]
	}

	avgPerRecord := median / float64(len(data))

	return TimingStats{
		MedianNs:       round2(median),
		MeanNs:         round2(mean),
		MinNs:          round2(samplesNs[0]),
		MaxNs:          round2(samplesNs[len(samplesNs)-1]),
		MedianUs:       round3(median / 1000.0),
		MedianMs:       round4(median / 1_000_000.0),
		AvgPerRecordNs: round2(avgPerRecord),
	}
}

func measureModuloSteps(data []dataset.Record) (float64, int) {
	if len(data) == 0 {
		return 0, 0
	}
	totalSteps := 0
	maxSteps := 0
	for i := range data {
		_, s := gcd.GCDIterativeWithSteps(data[i].Dosage, data[i].Frequency)
		totalSteps += s
		if s > maxSteps {
			maxSteps = s
		}
	}
	return float64(totalSteps) / float64(len(data)), maxSteps
}

func buildSummary(req Request, maxN, totalPoints int, speedupSum float64, speedupCount int) Summary {
	complexity := "O(n · log(min(a, b)))"
	if req.Scenario == dataset.ScenarioBest {
		complexity = "O(n) — O(1) per pasangan"
	} else if req.Scenario == dataset.ScenarioWorst {
		complexity = "O(n · log_φ(min(a, b))) — Batas atas Teorema Lamé"
	}

	faster := "N/A (mode tunggal)"
	avgSpeedup := 0.0
	obs := "Pengujian mode tunggal berhasil dijalankan. Pilih mode 'Perbandingan (Keduanya)' untuk melihat rasio speedup iteratif terhadap rekursif."

	if req.Mode == ModeBoth && speedupCount > 0 {
		avgSpeedup = round3(speedupSum / float64(speedupCount))
		if avgSpeedup >= 1.05 {
			faster = "Iteratif"
			obs = fmt.Sprintf(
				"Algoritma Euclidean Iteratif rata-rata %.2fx lebih cepat dibanding Rekursif pada skenario %q karena bebas overhead call stack (ruang O(1) vs O(log(min(a, b)))), meskipun keduanya memiliki orde pertumbuhan asimtotik yang sama.",
				avgSpeedup, req.Scenario,
			)
		} else if avgSpeedup <= 0.95 {
			faster = "Rekursif"
			obs = fmt.Sprintf(
				"Pada skenario %q, waktu eksekusi keduanya sangat berdekatan (rasio %.2fx). Perbedaan akan semakin tampak pada skenario Worst Case (Fibonacci) dengan kedalaman rekursi tinggi.",
				req.Scenario, avgSpeedup,
			)
		} else {
			faster = "Setara (~1.0x)"
			obs = fmt.Sprintf(
				"Performa Iteratif dan Rekursif relatif setara (rasio %.2fx) pada skenario %q karena jumlah langkah modulo kecil.",
				avgSpeedup, req.Scenario,
			)
		}
	}

	return Summary{
		Mode:                  req.Mode,
		Scenario:              req.Scenario,
		Trials:                req.Trials,
		TheoreticalComplexity: complexity,
		FasterAlgorithm:       faster,
		AvgSpeedupFactor:      avgSpeedup,
		TotalPoints:           totalPoints,
		MaxInputSize:          maxN,
		ObservationIndonesian: obs,
		ExecutedAt:            time.Now().Format("2006-01-02 15:04:05 MST"),
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
func round4(v float64) float64 { return math.Round(v*10000) / 10000 }
