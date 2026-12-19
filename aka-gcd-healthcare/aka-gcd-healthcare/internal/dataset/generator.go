package dataset

import (
	"fmt"
	"math/rand"
)

// Scenario mendefinisikan jenis pola data uji untuk analisis kompleksitas.
type Scenario string

const (
	// ScenarioNormal menghasilkan pasangan dosis/frekuensi medis realistis (average case).
	ScenarioNormal Scenario = "normal"
	// ScenarioBest menghasilkan pasangan habis dibagi (a % b == 0), 1 langkah modulo -> O(1) per record.
	ScenarioBest Scenario = "best"
	// ScenarioWorst menghasilkan pasangan bilangan Fibonacci berurutan F(k), F(k-1) -> langkah modulo maksimum (Teorema Lamé).
	ScenarioWorst Scenario = "worst"
	// ScenarioDataset menggunakan data dari CSV Healthcare Dataset yang sedang dimuat.
	ScenarioDataset Scenario = "dataset"
)

// ScenarioMeta menyimpan informasi deskriptif skenario uji untuk UI dan laporan.
type ScenarioMeta struct {
	ID          Scenario `json:"id"`
	Label       string   `json:"label"`
	Complexity  string   `json:"complexity"`
	Description string   `json:"description"`
}

// AvailableScenarios mengembalikan daftar seluruh skenario uji yang tersedia.
func AvailableScenarios() []ScenarioMeta {
	return []ScenarioMeta{
		{
			ID:          ScenarioNormal,
			Label:       "Kasus Normal (Rekam Medis Sintetis)",
			Complexity:  "O(n · log(min(a, b)))",
			Description: "Pasangan dosis dan frekuensi pengobatan acak realistis (Paracetamol, Ibuprofen, Aspirin, Penicillin, Lipitor, dll.) yang mencerminkan performa rata-rata.",
		},
		{
			ID:          ScenarioBest,
			Label:       "Best Case (Kelipatan Langsung, 1 Langkah)",
			Complexity:  "O(n) — O(1) per record",
			Description: "Nilai dosis merupakan kelipatan bulat langsung dari frekuensi (a mod b = 0) sehingga Euclidean berhenti dalam tepat 1 operasi modulo.",
		},
		{
			ID:          ScenarioWorst,
			Label:       "Worst Case (Pasangan Fibonacci — Teorema Lamé)",
			Complexity:  "O(n · log_φ(min(a, b)))",
			Description: "Pasangan bilangan Fibonacci berurutan F(k) dan F(k-1) berskala besar (hingga F(92)) yang memaksimalkan jumlah langkah modulo & kedalaman call stack.",
		},
		{
			ID:          ScenarioDataset,
			Label:       "Dataset CSV (Healthcare Dataset)",
			Complexity:  "O(n · log(min(a, b)))",
			Description: "Menggunakan data rekam medis dari file CSV Healthcare Dataset (bawaan atau unggahan Kaggle) yang dipetakan ke rasio dosis/frekuensi.",
		},
	}
}

var (
	sampleConditions = []string{"Hypertension", "Diabetes", "Asthma", "Arthritis", "Cancer", "Obesity"}
	sampleMeds       = []string{"Paracetamol", "Ibuprofen", "Aspirin", "Penicillin", "Lipitor", "Amoxicillin", "Metformin"}
	fibCache         = precomputeFibonacciInt64()
)

// precomputeFibonacciInt64 menghasilkan deret Fibonacci hingga F(92) = 7540113804746346429 (batas aman int64).
func precomputeFibonacciInt64() []int64 {
	fibs := make([]int64, 93)
	fibs[0] = 0
	fibs[1] = 1
	for i := 2; i < len(fibs); i++ {
		fibs[i] = fibs[i-1] + fibs[i-2]
	}
	return fibs
}

// Generate menghasilkan slice Record berukuran n berdasarkan skenario dan seed deterministik.
// Jika skenario adalah ScenarioDataset, loadedCSV akan digunakan (dan diputar secara siklis jika n > len(loadedCSV)).
func Generate(scenario Scenario, n int, seed int64, loadedCSV []Record) []Record {
	if n <= 0 {
		return nil
	}

	rng := rand.New(rand.NewSource(seed))
	records := make([]Record, n)

	switch scenario {
	case ScenarioBest:
		// Best case: dosage = multiplier * frequency -> a % b == 0 (1 langkah modulo)
		baseFreqs := []int64{12, 15, 20, 24, 30, 40, 48, 60, 75, 100, 120, 250}
		for i := 0; i < n; i++ {
			freq := baseFreqs[rng.Intn(len(baseFreqs))]
			mult := int64(rng.Intn(40) + 2)
			records[i] = Record{
				ID:               i + 1,
				PatientName:      fmt.Sprintf("Pasien Best #%d", i+1),
				MedicalCondition: sampleConditions[i%len(sampleConditions)],
				Medication:       sampleMeds[i%len(sampleMeds)],
				Dosage:           freq * mult,
				Frequency:        freq,
				Unit:             "mg / pemberian",
				Source:           "synthetic-best",
			}
		}

	case ScenarioWorst:
		// Worst case (Teorema Lamé): pasangan bilangan Fibonacci berurutan F(k), F(k-1)
		// Menggunakan k di rentang [80..92] agar setiap pemanggilan membutuhkan ~79..91 langkah modulo
		// sehingga overhead call stack rekursif vs loop iteratif terlihat jelas secara empiris.
		const minK = 80
		const maxK = 92
		for i := 0; i < n; i++ {
			k := minK + (i % (maxK - minK + 1))
			records[i] = Record{
				ID:               i + 1,
				PatientName:      fmt.Sprintf("Uji Fib(%d,%d) #%d", k, k-1, i+1),
				MedicalCondition: "Stress Test (Teorema Lamé)",
				Medication:       fmt.Sprintf("Fib(%d) / Fib(%d)", k, k-1),
				Dosage:           fibCache[k],
				Frequency:        fibCache[k-1],
				Unit:             "mcg / siklus",
				Source:           "synthetic-worst",
			}
		}

	case ScenarioDataset:
		if len(loadedCSV) > 0 {
			for i := 0; i < n; i++ {
				base := loadedCSV[i%len(loadedCSV)]
				base.ID = i + 1
				records[i] = base
			}
			return records
		}
		// Fallback ke normal apabila CSV kosong
		return Generate(ScenarioNormal, n, seed, nil)

	default: // ScenarioNormal
		// Kasus normal: rentang realistis dosis (mcg/mg) dan frekuensi/interval pengobatan
		for i := 0; i < n; i++ {
			dosage := int64(rng.Intn(99500) + 500) // 500 .. 100.000 mcg/mg
			freq := int64(rng.Intn(4990) + 10)     // 10 .. 5.000 satuan frekuensi/menit/jam
			records[i] = Record{
				ID:               i + 1,
				PatientName:      fmt.Sprintf("Pasien #%d", i+1),
				MedicalCondition: sampleConditions[rng.Intn(len(sampleConditions))],
				Medication:       sampleMeds[rng.Intn(len(sampleMeds))],
				Dosage:           dosage,
				Frequency:        freq,
				Unit:             "mcg / interval",
				Source:           "synthetic-normal",
			}
		}
	}

	return records
}
