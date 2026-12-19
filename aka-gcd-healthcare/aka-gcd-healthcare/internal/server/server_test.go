package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"aka-gcd-healthcare/internal/benchmark"
	"aka-gcd-healthcare/internal/dataset"
)

func TestServerEndpoints(t *testing.T) {
	records, info, err := dataset.LoadCSVFile("../../data/sample_healthcare.csv")
	if err != nil {
		t.Fatalf("gagal memuat sample CSV: %v", err)
	}
	app := New(os.DirFS("../../web"), "../../data/sample_healthcare.csv", records, info)
	handler := app.Routes()

	// 1. Static index.html
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("Penyederhanaan Rasio Dosis")) {
		t.Fatalf("GET / gagal: status=%d", rec.Code)
	}

	// 2. GET /api/info
	req = httptest.NewRequest(http.MethodGet, "/api/info", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/info gagal: status=%d", rec.Code)
	}

	// 3. POST /api/benchmark
	body := []byte(`{"mode":"both","scenario":"worst","input_sizes":[1,10,100],"trials":3}`)
	req = httptest.NewRequest(http.MethodPost, "/api/benchmark", bytes.NewReader(body))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/benchmark gagal: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var benchResp benchmark.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &benchResp); err != nil {
		t.Fatalf("gagal decode respons benchmark: %v", err)
	}
	if len(benchResp.Points) != 3 {
		t.Fatalf("diharapkan 3 titik hasil, dapat %d", len(benchResp.Points))
	}

	// 4. POST /api/simplify (edge case Fib(92,91))
	simpBody := []byte(`{"dosage":7540113804746346429,"frequency":4660046610375530309,"method":"both"}`)
	req = httptest.NewRequest(http.MethodPost, "/api/simplify", bytes.NewReader(simpBody))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte(`"consistent":true`)) {
		t.Fatalf("POST /api/simplify gagal: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
