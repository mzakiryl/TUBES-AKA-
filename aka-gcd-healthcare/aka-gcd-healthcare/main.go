package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"

	"aka-gcd-healthcare/internal/dataset"
	"aka-gcd-healthcare/internal/server"
)

//go:embed web/*
var embeddedWebFS embed.FS

func main() {
	port := flag.Int("port", 8080, "Port HTTP server web UI")
	dataPath := flag.String("data", "data/sample_healthcare.csv", "Path ke file CSV Healthcare Dataset")
	flag.Parse()

	// Muat dataset CSV bawaan bila tersedia; bila tidak ada, aplikasi tetap berjalan dengan generator sintetis.
	var records []dataset.Record
	var info dataset.DatasetInfo
	if _, err := os.Stat(*dataPath); err == nil {
		loaded, loadedInfo, loadErr := dataset.LoadCSVFile(*dataPath)
		if loadErr != nil {
			log.Printf("Peringatan: gagal memuat CSV %q (%v); gunakan generator sintetis atau unggah CSV dari UI.", *dataPath, loadErr)
		} else {
			records = loaded
			info = loadedInfo
			log.Printf("Dataset CSV dimuat: %s (%d baris, format: %s)", info.Name, info.TotalRecords, info.Format)
		}
	} else {
		log.Printf("Info: file %q tidak ditemukan; generator sintetis siap digunakan.", *dataPath)
	}

	// Gunakan folder web/ lokal apabila ada (memudahkan pengembangan UI), atau fallback ke embedded FS.
	var webFS fs.FS
	if stat, err := os.Stat("web/index.html"); err == nil && !stat.IsDir() {
		webFS = os.DirFS("web")
	} else {
		sub, err := fs.Sub(embeddedWebFS, "web")
		if err != nil {
			log.Fatalf("Gagal menyiapkan static web assets: %v", err)
		}
		webFS = sub
	}

	app := server.New(webFS, *dataPath, records, info)
	addr := fmt.Sprintf(":%d", *port)

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           app.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	log.Printf("==================================================================")
	log.Printf("  Tugas Besar AKA — Topik #97: FPB/GCD Euclidean (Domain Kesehatan)")
	log.Printf("  Aplikasi berjalan di: http://localhost:%d", *port)
	log.Printf("  Tekan Ctrl+C untuk menghentikan server.")
	log.Printf("==================================================================")

	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Server berhenti dengan error: %v", err)
	}
}
