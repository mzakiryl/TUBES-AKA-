package gcd

import (
	"math"
	"testing"
)

func TestGCDIterativeAndRecursiveConsistency(t *testing.T) {
	tests := []struct {
		name string
		a, b int64
		want uint64
	}{
		{"medis normal 1500:600", 1500, 600, 300},
		{"medis normal 500:3", 500, 3, 1},
		{"best case kelipatan langsung", 1000, 250, 250},
		{"nilai sama", 750, 750, 750},
		{"keduanya nol", 0, 0, 0},
		{"a nol", 0, 420, 420},
		{"b nol", 420, 0, 420},
		{"a negatif", -750, 300, 150},
		{"b negatif", 750, -300, 150},
		{"keduanya negatif", -1200, -450, 150},
		{"worst case Fibonacci F(92) dan F(91)", 7540113804746346429, 4660046610375530309, 1},
		{"batas MinInt64 dengan 0", math.MinInt64, 0, 1 << 63},
		{"batas MinInt64 dengan 2", math.MinInt64, 2, 2},
		{"batas MinInt64 dengan MaxInt64", math.MinInt64, math.MaxInt64, 1},
		{"batas MinInt64 dengan MinInt64", math.MinInt64, math.MinInt64, 1 << 63},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotItr := GCDIterative(tc.a, tc.b)
			gotRec := GCDRecursive(tc.a, tc.b)

			if gotItr != tc.want {
				t.Errorf("GCDIterative(%d, %d) = %d; ingin %d", tc.a, tc.b, gotItr, tc.want)
			}
			if gotRec != tc.want {
				t.Errorf("GCDRecursive(%d, %d) = %d; ingin %d", tc.a, tc.b, gotRec, tc.want)
			}
			if gotItr != gotRec {
				t.Errorf("inkonsistensi Iteratif (%d) vs Rekursif (%d)", gotItr, gotRec)
			}

			gotItrS, stepsItr := GCDIterativeWithSteps(tc.a, tc.b)
			gotRecS, stepsRec := GCDRecursiveWithSteps(tc.a, tc.b)
			if gotItrS != tc.want || gotRecS != tc.want {
				t.Errorf("WithSteps menghasilkan GCD salah: itr=%d rec=%d want=%d", gotItrS, gotRecS, tc.want)
			}
			if stepsItr != stepsRec {
				t.Errorf("jumlah langkah modulo berbeda: itr=%d rec=%d", stepsItr, stepsRec)
			}
		})
	}
}

func TestSimplifyRatio(t *testing.T) {
	r := SimplifyRatio(1500, 600, "iterative")
	if r.GCD != 300 || r.SimplifiedDosage != 5 || r.SimplifiedFrequency != 2 {
		t.Fatalf("hasil penyederhanaan tidak sesuai: %+v", r)
	}

	rZero := SimplifyRatio(0, 0, "recursive")
	if rZero.GCD != 0 || rZero.SimplifiedDosage != 0 || rZero.SimplifiedFrequency != 0 {
		t.Fatalf("edge case 0:0 tidak ditangani aman: %+v", rZero)
	}

	rMin := SimplifyRatio(math.MinInt64, 1, "iterative")
	if rMin.GCD != 1 || rMin.SimplifiedDosage != math.MinInt64 || rMin.SimplifiedFrequency != 1 {
		t.Fatalf("edge case MinInt64:1 tidak aman: %+v", rMin)
	}
}

func BenchmarkGCDIterativeWorstCase(b *testing.B) {
	var sink uint64
	for i := 0; i < b.N; i++ {
		sink ^= GCDIterative(7540113804746346429, 4660046610375530309)
	}
	_ = sink
}

func BenchmarkGCDRecursiveWorstCase(b *testing.B) {
	var sink uint64
	for i := 0; i < b.N; i++ {
		sink ^= GCDRecursive(7540113804746346429, 4660046610375530309)
	}
	_ = sink
}
