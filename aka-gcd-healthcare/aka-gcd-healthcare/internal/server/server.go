package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"sync"

	"aka-gcd-healthcare/internal/benchmark"
	"aka-gcd-healthcare/internal/dataset"
	"aka-gcd-healthcare/internal/gcd"
)

// AppServer mengelola state dataset aktif dan seluruh endpoint HTTP/API.
type AppServer struct {
	mu             sync.RWMutex
	records        []dataset.Record
	datasetInfo    dataset.DatasetInfo
	defaultCSVPath string
	webFS          fs.FS
}

// New membuat instance AppServer baru beserta file statis web dan dataset awal.
func New(webFS fs.FS, defaultCSVPath string, initialRecords []dataset.Record, info dataset.DatasetInfo) *AppServer {
	return &AppServer{
		records:        initialRecords,
		datasetInfo:    info,
		defaultCSVPath: defaultCSVPath,
		webFS:          webFS,
	}
}

// Routes mendaftarkan seluruh route API dan static file server pada ServeMux.
func (s *AppServer) Routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/info", s.handleInfo)
	mux.HandleFunc("/api/benchmark", s.handleBenchmark)
	mux.HandleFunc("/api/simplify", s.handleSimplify)
	mux.HandleFunc("/api/upload-csv", s.handleUploadCSV)
	mux.HandleFunc("/api/reset-csv", s.handleResetCSV)

	fileServer := http.FileServer(http.FS(s.webFS))
	mux.Handle("/", fileServer)

	return withCommonHeaders(mux)
}

func withCommonHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(w, r)
	})
}

func (s *AppServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "gunakan metode GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *AppServer) handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "gunakan metode GET")
		return
	}

	s.mu.RLock()
	info := s.datasetInfo
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"topic_number":           97,
		"algorithm":              "FPB / GCD (Algoritma Euclidean)",
		"theoretical_complexity": "O(log(min(a, b)))",
		"domain":                 "Kesehatan — Penyederhanaan Rasio Dosis/Frekuensi Pengobatan",
		"dataset_reference":      "Healthcare Dataset (kaggle.com/datasets/prasad22/healthcare-dataset) / WHO Global Health Observatory",
		"default_input_sizes":    benchmark.DefaultInputSizes,
		"max_input_size":         benchmark.MaxAllowedInputSize,
		"scenarios":              dataset.AvailableScenarios(),
		"active_dataset":         info,
	})
}

func (s *AppServer) handleBenchmark(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "gunakan metode POST")
		return
	}

	var req benchmark.Request
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("format JSON tidak valid: %v", err))
		return
	}

	s.mu.RLock()
	loaded := make([]dataset.Record, len(s.records))
	copy(loaded, s.records)
	s.mu.RUnlock()

	resp, err := benchmark.Run(req, loaded)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, resp)
}

type simplifyRequest struct {
	Dosage    int64  `json:"dosage"`
	Frequency int64  `json:"frequency"`
	Method    string `json:"method"` // iterative, recursive, both
}

func (s *AppServer) handleSimplify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "gunakan metode POST")
		return
	}

	var req simplifyRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("format JSON tidak valid: %v", err))
		return
	}

	if req.Method == "" {
		req.Method = "both"
	}

	out := map[string]any{}
	switch req.Method {
	case "iterative":
		out["iterative"] = gcd.SimplifyRatio(req.Dosage, req.Frequency, "iterative")
	case "recursive":
		out["recursive"] = gcd.SimplifyRatio(req.Dosage, req.Frequency, "recursive")
	case "both":
		itr := gcd.SimplifyRatio(req.Dosage, req.Frequency, "iterative")
		rec := gcd.SimplifyRatio(req.Dosage, req.Frequency, "recursive")
		out["iterative"] = itr
		out["recursive"] = rec
		out["consistent"] = itr.GCD == rec.GCD &&
			itr.SimplifiedDosage == rec.SimplifiedDosage &&
			itr.SimplifiedFrequency == rec.SimplifiedFrequency
	default:
		writeError(w, http.StatusBadRequest, "method harus iterative, recursive, atau both")
		return
	}

	writeJSON(w, http.StatusOK, out)
}

func (s *AppServer) handleUploadCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "gunakan metode POST")
		return
	}

	// Batas ukuran file CSV 32 MB (cukup untuk dataset penuh Kaggle Healthcare Dataset ~55.500 baris)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("gagal membaca unggahan form: %v", err))
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "field file CSV tidak ditemukan")
		return
	}
	defer file.Close()

	records, info, err := dataset.ParseCSV(file, header.Filename)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	s.mu.Lock()
	s.records = records
	s.datasetInfo = info
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"message":        fmt.Sprintf("Berhasil memuat %d baris rekam medis dari %s", info.TotalRecords, info.Name),
		"active_dataset": info,
	})
}

func (s *AppServer) handleResetCSV(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "gunakan metode POST")
		return
	}

	if s.defaultCSVPath == "" {
		writeError(w, http.StatusBadRequest, "dataset CSV bawaan tidak tersedia")
		return
	}

	records, info, err := dataset.LoadCSVFile(s.defaultCSVPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("gagal memuat ulang dataset bawaan: %v", err))
		return
	}

	s.mu.Lock()
	s.records = records
	s.datasetInfo = info
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"message":        "Dataset dikembalikan ke sampel bawaan.",
		"active_dataset": info,
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
