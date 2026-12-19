package dataset

import (
	"strings"
	"testing"

	"aka-gcd-healthcare/internal/gcd"
)

func TestParseCSVDirectFormat(t *testing.T) {
	csvData := "patient_name,medication,dosage,frequency\nBudi,Paracetamol,1500,600\nSiti,Ibuprofen,800,400\n"
	records, info, err := ParseCSV(strings.NewReader(csvData), "custom.csv")
	if err != nil {
		t.Fatalf("ParseCSV direct gagal: %v", err)
	}
	if info.Format != "direct-dosage-frequency" || len(records) != 2 {
		t.Fatalf("hasil ParseCSV tidak sesuai: format=%s len=%d", info.Format, len(records))
	}
	if records[0].Dosage != 1500 || records[0].Frequency != 600 {
		t.Fatalf("baris pertama salah: %+v", records[0])
	}
}

func TestParseCSVKaggleSchema(t *testing.T) {
	records, info, err := LoadCSVFile("../../data/sample_healthcare.csv")
	if err != nil {
		t.Fatalf("gagal membaca sample_healthcare.csv: %v", err)
	}
	if info.Format != "kaggle-healthcare" || len(records) < 20 {
		t.Fatalf("format atau jumlah baris sample CSV tidak sesuai: %+v", info)
	}
	for _, r := range records {
		if r.Dosage <= 0 || r.Frequency <= 0 {
			t.Fatalf("dosis/frekuensi hasil derivasi harus positif: %+v", r)
		}
	}
}

func TestScenarioGenerators(t *testing.T) {
	best := Generate(ScenarioBest, 50, 97, nil)
	for _, r := range best {
		_, steps := gcd.GCDIterativeWithSteps(r.Dosage, r.Frequency)
		if steps != 1 {
			t.Fatalf("best case harus selesai dalam 1 langkah modulo, dapat %d untuk (%d, %d)", steps, r.Dosage, r.Frequency)
		}
	}

	worst := Generate(ScenarioWorst, 20, 97, nil)
	for _, r := range worst {
		g, steps := gcd.GCDIterativeWithSteps(r.Dosage, r.Frequency)
		if g != 1 {
			t.Fatalf("pasangan Fibonacci berurutan harus koprima (GCD=1), dapat %d", g)
		}
		if steps < 75 {
			t.Fatalf("worst case Fibonacci diharapkan membutuhkan >= 75 langkah, dapat %d", steps)
		}
	}
}
