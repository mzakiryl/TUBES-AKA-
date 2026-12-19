package benchmark

import (
	"testing"

	"aka-gcd-healthcare/internal/dataset"
)

func TestBenchmarkRunAllModesAndScenarios(t *testing.T) {
	req := Request{
		Mode:       ModeBoth,
		Scenario:   dataset.ScenarioWorst,
		InputSizes: []int{1, 10, 100},
		Trials:     3,
		Seed:       97,
	}

	resp, err := Run(req, nil)
	if err != nil {
		t.Fatalf("Run gagal: %v", err)
	}
	if len(resp.Points) != 3 {
		t.Fatalf("jumlah titik hasil harus 3, dapat %d", len(resp.Points))
	}
	for _, p := range resp.Points {
		if p.Iterative == nil || p.Recursive == nil {
			t.Fatalf("mode both harus mengisi metrik iterative dan recursive: %+v", p)
		}
		if p.Iterative.MedianNs <= 0 || p.Recursive.MedianNs <= 0 {
			t.Fatalf("running time harus positif: %+v", p)
		}
		if p.AvgModuloSteps < 75 {
			t.Fatalf("worst case harus memiliki rata-rata langkah modulo tinggi, dapat %.2f", p.AvgModuloSteps)
		}
	}
}

func TestRequestValidation(t *testing.T) {
	bad := Request{InputSizes: []int{-5}}
	if _, err := Run(bad, nil); err == nil {
		t.Fatalf("input size negatif seharusnya ditolak")
	}

	tooBig := Request{InputSizes: []int{MaxAllowedInputSize + 1}}
	if _, err := Run(tooBig, nil); err == nil {
		t.Fatalf("input size melebihi batas seharusnya ditolak")
	}
}
