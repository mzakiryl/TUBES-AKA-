# Tugas Besar AKA — Topik #97: FPB / GCD (Algoritma Euclidean)

Aplikasi web berbasis **Golang** (tanpa ketergantungan eksternal / 100% *standard library*) untuk menganalisis dan membandingkan efisiensi **Algoritma Euclidean** versi **Iteratif** dan **Rekursif** pada studi kasus **Kesehatan**: penyederhanaan rasio dosis/frekuensi pengobatan dari *Healthcare Dataset*.

## Struktur Proyek

```text
aka-gcd-healthcare/
├── go.mod                          # Definisi modul Go
├── main.go                         # Entrypoint HTTP server & CLI flags (-port, -data)
├── data/
│   └── sample_healthcare.csv       # Sampel CSV berformat Kaggle Healthcare Dataset (30 baris)
├── internal/
│   ├── gcd/
│   │   ├── euclidean.go            # Implementasi GCD iteratif, rekursif, & SimplifyRatio (edge-case safe)
│   │   └── euclidean_test.go       # Unit test & Go benchmark (termasuk MinInt64, nol, negatif, Fibonacci)
│   ├── dataset/
│   │   ├── loader.go               # Pembaca CSV otomatis (Kaggle Healthcare Dataset & format dosage,frequency)
│   │   ├── generator.go            # Generator skenario: normal, best (1 langkah), worst (Fibonacci), dataset
│   │   └── dataset_test.go         # Unit test loader & generator
│   ├── benchmark/
│   │   ├── runner.go               # Engine pengukuran running time (time.Now/Since, warmup, median trials)
│   │   └── runner_test.go          # Unit test benchmark engine
│   └── server/
│       └── server.go               # REST API (/api/info, /api/benchmark, /api/simplify, /api/upload-csv)
├── web/
│   ├── index.html                  # Antarmuka web (5 fitur wajib + kalkulator edge cases + unggah CSV)
│   ├── styles.css                  # Styling responsif & aksesibel
│   └── app.js                      # Logika interaktif, grafik Canvas HD (linear/log), ekspor PNG & CSV
└── LAPORAN_TEMPLATE.md             # Draf lengkap 7 bagian wajib laporan Tugas Besar
```

## Cara Menjalankan

```bash
go mod tidy
go run .
```

Lalu buka browser pada alamat:
`http://localhost:8080`

### Opsi CLI Tambahan
- Mengganti port server: `go run . -port 9090`
- Memuat langsung dataset Kaggle lokal saat startup: `go run . -data /path/ke/healthcare_dataset.csv`
- Menjalankan seluruh unit test: `go test -v ./...`
- Menjalankan Go micro-benchmark bawaan: `go test -bench=. -benchmem ./internal/gcd`

## 5 Fitur Wajib yang Tersedia
1. **Antarmuka Utama**: Konteks studi kasus kesehatan Topik #97, ringkasan KPI, dan metadata dataset aktif.
2. **Pemilihan Algoritma**: Mode Iteratif saja, Rekursif saja, atau Perbandingan (Keduanya).
3. **Pengaturan Input Size & Skenario**: Preset (`1..10.000`, `1..50.000`, dll.), input kustom, jumlah *trials*, serta skenario `Normal`, `Best Case`, `Worst Case (Fibonacci)`, dan `Dataset CSV`.
4. **Tabel Perbandingan Running Time**: Menampilkan waktu median, waktu rata-rata per record (`ns/rec`), jumlah langkah modulo, rasio speedup, serta sampel hasil penyederhanaan rasio medis + ekspor CSV.
5. **Visualisasi Grafik Interaktif**: Grafik perbandingan *running time* iteratif vs. rekursif dengan tooltip, pilihan skala Linear/Log10, metrik Total vs. per-record, serta unduh gambar PNG siap tempel di laporan.
