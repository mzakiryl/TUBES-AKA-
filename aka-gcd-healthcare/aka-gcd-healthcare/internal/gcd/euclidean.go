// Package gcd mengimplementasikan Algoritma Euclidean untuk mencari Faktor Persekutuan Terbesar (FPB/GCD)
// dalam dua pendekatan: iteratif dan rekursif, beserta utilitas penyederhanaan rasio dosis/frekuensi
// pada studi kasus data rekam medis (Healthcare Dataset).
//
// Dasar Pemilihan Algoritma:
//   - Pendekatan Iteratif: Menggunakan perulangan `for` tanpa alokasi frame fungsi baru pada call stack,
//     sehingga memiliki kompleksitas ruang O(1) dan overhead konstanta yang sangat kecil. Ideal untuk
//     pemrosesan batch rekam medis skala besar di sistem klinis/rumah sakit.
//   - Pendekatan Rekursif: Merepresentasikan relasi rekurensi matematis Euclidean secara langsung:
//     GCD(a, b) = GCD(b, a mod b) dengan kasus dasar GCD(a, 0) = a. Sangat ekspresif dan mudah
//     dibuktikan kebenarannya secara induktif, namun membutuhkan ruang call stack O(log(min(a, b)))
//     serta memiliki overhead pemanggilan fungsi pada setiap langkah modulo.
//
// Kompleksitas Waktu Teoretis:
//   - Best Case   : O(1) — terjadi saat b == 0 atau a habis dibagi b (a % b == 0) dalam 1 langkah.
//   - Average Case: O(log(min(a, b))) — rata-rata sekitar (12 * ln(2) / pi^2) * ln(min(a, b)) langkah.
//   - Worst Case  : O(log(min(a, b))) — berdasarkan Teorema Lamé, jumlah langkah maksimum terjadi pada
//     pasangan bilangan Fibonacci berurutan F(k) dan F(k-1), yakni tepat O(log_phi(min(a, b))) langkah.
package gcd

import "fmt"

// RatioResult menyimpan hasil penyederhanaan rasio dosis terhadap frekuensi pengobatan.
type RatioResult struct {
	OriginalDosage      int64  `json:"original_dosage"`
	OriginalFrequency   int64  `json:"original_frequency"`
	GCD                 uint64 `json:"gcd"`
	SimplifiedDosage    int64  `json:"simplified_dosage"`
	SimplifiedFrequency int64  `json:"simplified_frequency"`
	SimplifiedRatioText string `json:"simplified_ratio"`
	Steps               int    `json:"steps"`
	Method              string `json:"method"`
	Note                string `json:"note,omitempty"`
}

// absUint64 mengonversi int64 ke nilai absolut bertipe uint64 secara aman tanpa overflow,
// termasuk untuk kasus batas math.MinInt64 (-9223372036854775808).
func absUint64(n int64) uint64 {
	if n < 0 {
		// Menambah 1 terlebih dahulu sebelum negasi mencegah overflow pada math.MinInt64.
		return uint64(-(n + 1)) + 1
	}
	return uint64(n)
}

// GCDIterative menghitung FPB/GCD dari dua bilangan bulat menggunakan Algoritma Euclidean iteratif.
// Kompleksitas Waktu : O(log(min(|a|, |b|)))
// Kompleksitas Ruang : O(1)
//
// Penanganan edge cases:
//   - Jika a == 0 dan b == 0 -> mengembalikan 0.
//   - Jika salah satu bernilai 0 -> mengembalikan nilai absolut bilangan lainnya.
//   - Nilai negatif dikonversi secara aman ke uint64 agar tidak terjadi panic/overflow pada math.MinInt64.
//go:noinline
func GCDIterative(a, b int64) uint64 {
	ua, ub := absUint64(a), absUint64(b)
	for ub != 0 {
		ua, ub = ub, ua%ub
	}
	return ua
}

// GCDRecursive menghitung FPB/GCD dari dua bilangan bulat menggunakan Algoritma Euclidean rekursif.
// Kompleksitas Waktu : O(log(min(|a|, |b|)))
// Kompleksitas Ruang : O(log(min(|a|, |b|))) karena kedalaman call stack rekursi.
//
// Penanganan edge cases identik dengan GCDIterative melalui normalisasi nilai absolut uint64.
//
//go:noinline
func GCDRecursive(a, b int64) uint64 {
	return gcdRecursiveUint64(absUint64(a), absUint64(b))
}

// gcdRecursiveUint64 adalah helper rekursif murni pada uint64 agar tidak mengulang konversi tanda.
//
//go:noinline
func gcdRecursiveUint64(a, b uint64) uint64 {
	if b == 0 {
		return a
	}
	return gcdRecursiveUint64(b, a%b)
}

// GCDIterativeWithSteps menghitung FPB secara iteratif sekaligus mencatat jumlah operasi modulo.
func GCDIterativeWithSteps(a, b int64) (uint64, int) {
	ua, ub := absUint64(a), absUint64(b)
	steps := 0
	for ub != 0 {
		ua, ub = ub, ua%ub
		steps++
	}
	return ua, steps
}

// GCDRecursiveWithSteps menghitung FPB secara rekursif sekaligus mencatat kedalaman/jumlah langkah modulo.
func GCDRecursiveWithSteps(a, b int64) (uint64, int) {
	return gcdRecursiveSteps(absUint64(a), absUint64(b), 0)
}

func gcdRecursiveSteps(a, b uint64, steps int) (uint64, int) {
	if b == 0 {
		return a, steps
	}
	return gcdRecursiveSteps(b, a%b, steps+1)
}

// SimplifyRatio menyederhanakan pasangan nilai (dosage, frequency) menjadi rasio paling sederhana
// menggunakan metode "iterative" atau "recursive".
func SimplifyRatio(dosage, frequency int64, method string) RatioResult {
	var g uint64
	var steps int

	switch method {
	case "recursive":
		g, steps = GCDRecursiveWithSteps(dosage, frequency)
	default:
		method = "iterative"
		g, steps = GCDIterativeWithSteps(dosage, frequency)
	}

	res := RatioResult{
		OriginalDosage:    dosage,
		OriginalFrequency: frequency,
		GCD:               g,
		Steps:             steps,
		Method:            method,
	}

	// Kasus tepi: kedua nilai nol
	if g == 0 {
		res.SimplifiedDosage = 0
		res.SimplifiedFrequency = 0
		res.SimplifiedRatioText = "0 : 0 (tidak terdefinisi)"
		res.Note = "Kedua nilai bernilai nol sehingga rasio tidak terdefinisi."
		return res
	}

	// Gunakan pembagian aman pada nilai absolut lalu kembalikan tanda aslinya.
	simpD := absUint64(dosage) / g
	simpF := absUint64(frequency) / g

	res.SimplifiedDosage = signedFromAbs(simpD, dosage < 0)
	res.SimplifiedFrequency = signedFromAbs(simpF, frequency < 0)

	if dosage < 0 || frequency < 0 {
		res.Note = "Nilai negatif dinormalisasi dengan nilai absolut saat menghitung FPB."
	}

	if dosage == 0 || frequency == 0 {
		res.Note = "Salah satu komponen bernilai nol; FPB adalah nilai absolut komponen lainnya."
	}

	res.SimplifiedRatioText = fmt.Sprintf("%d : %d", res.SimplifiedDosage, res.SimplifiedFrequency)
	return res
}

// signedFromAbs mengonversi nilai absolut uint64 kembali ke int64 dengan tanda yang aman
// termasuk bila nilainya tepat 2^63 (math.MinInt64).
func signedFromAbs(v uint64, negative bool) int64 {
	if negative {
		if v >= 1<<63 {
			return -1 << 63
		}
		return -int64(v)
	}
	if v >= 1<<63 {
		return 1<<63 - 1
	}
	return int64(v)
}
