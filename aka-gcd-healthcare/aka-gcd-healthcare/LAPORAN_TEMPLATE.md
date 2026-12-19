# LAPORAN TUGAS BESAR
# ANALISIS KOMPLEKSITAS ALGORITMA (SEMESTER GANJIL 2026/2027)

---

## 1. Judul Laporan
**Analisis Perbandingan Efisiensi Algoritma Euclidean (FPB/GCD) Pendekatan Iteratif dan Rekursif untuk Penyederhanaan Rasio Dosis/Frekuensi Pengobatan pada Data Rekam Medis (*Healthcare Dataset*)**

> **Topik Terpilih:** Nomor 97 — FPB / GCD (Algoritma Euclidean) | Kompleksitas Teoretis: `O(log(min(a, b)))` | Domain: Kesehatan

---

## 2. Nama Anggota Kelompok
*(Lengkapi data anggota kelompok di bawah ini)*

| No | Nama Lengkap | NIM | Kelas | Peran / Kontribusi |
|----|--------------|-----|-------|--------------------|
| 1  | `[Isi Nama Anggota 1]` | `[Isi NIM]` | `[Isi Kelas]` | `[Misal: Implementasi Algoritma & Benchmark Go]` |
| 2  | `[Isi Nama Anggota 2]` | `[Isi NIM]` | `[Isi Kelas]` | `[Misal: Antarmuka Web, Grafik, & Analisis Laporan]` |
| 3  | `[Opsional / Hapus jika berdua]` | `[Isi NIM]` | `[Isi Kelas]` | `[Isi Peran]` |

---

## 3. Deskripsi Studi Kasus Permasalahan

Dalam pengelolaan sistem informasi kesehatan dan rekam medis elektronik (*Electronic Health Records*), tenaga medis dan farmasi klinis sering perlu menstandarkan serta membandingkan **rasio dosis terhadap frekuensi atau durasi pemberian obat** (misalnya total dosis dalam `mg`/`mcg` dibandingkan dengan jumlah kali pemberian selama masa rawat inap).

Sebagai contoh:
- Pasien A menerima total `1500 mg` Paracetamol dalam `600` satuan interval/pemberian -> disederhanakan menjadi rasio `5 : 2` (dengan `FPB = 300`).
- Pasien B menerima total `1000 mg` Ibuprofen dalam `250` satuan -> disederhanakan menjadi `4 : 1` (dengan `FPB = 250`).

Pada skala dataset rekam medis besar—seperti **Healthcare Dataset** dari Kaggle (`kaggle.com/datasets/prasad22/healthcare-dataset`, terdiri atas ribuan hingga puluhan ribu catatan pasien dengan atribut `Medication`, `Medical Condition`, `Age`, `Date of Admission`, `Discharge Date`, dan `Billing Amount`) maupun indikator kesehatan **WHO Global Health Observatory**—penyederhanaan rasio harus dilakukan secara cepat, akurat, dan tahan terhadap *edge cases* (nilai nol, negatif, maupun bilangan 64-bit besar).

Untuk menyelesaikan persoalan penyederhanaan rasio $\frac{a}{b}$ menjadi bentuk paling sederhana $\frac{a / \text{FPB}(a,b)}{b / \text{FPB}(a,b)}$, digunakan **Algoritma Euclidean** karena jauh lebih efisien dibandingkan pencarian faktor secara *brute-force* (`O(min(a, b))`).

---

## 4. Deskripsi Algoritma Iteratif dan Rekursif

### 4.1 Alasan Pemilihan Kedua Pendekatan
1. **Pendekatan Iteratif (`GCDIterative`)** dipilih karena merepresentasikan eksekusi produksi yang optimal secara memori (`O(1)` ruang tambahan) tanpa menciptakan *stack frame* baru pada setiap operasi modulo. Cocok untuk pemrosesan *batch* puluhan ribu rekam medis.
2. **Pendekatan Rekursif (`GCDRecursive`)** dipilih karena memodelkan definisi matematis relasi rekurensi Euclidean secara langsung ($\gcd(a, b) = \gcd(b, a \bmod b)$ dengan kasus dasar $\gcd(a, 0) = a$), sehingga mudah dibuktikan kebenarannya secara induksi matematis dan menjadi pembanding ideal untuk mengamati biaya *call stack overhead* secara empiris.

### 4.2 Pseudocode & Implementasi Ringkas (Golang)

#### A. Algoritma Euclidean Iteratif
```text
FUNCTION GCDIterative(a, b):
    ua <- |a|
    ub <- |b|
    WHILE ub != 0 DO
        temp <- ua mod ub
        ua <- ub
        ub <- temp
    END WHILE
    RETURN ua
END FUNCTION
```
- **Kompleksitas Waktu:** $O(\log(\min(|a|, |b|)))$ per pasangan; $O(n \cdot \log(\min(a, b)))$ untuk $n$ rekam medis.
- **Kompleksitas Ruang:** $O(1)$ (hanya menggunakan variabel lokal tetap `ua` dan `ub`).

#### B. Algoritma Euclidean Rekursif
```text
FUNCTION GCDRecursive(a, b):
    RETURN gcdRec(|a|, |b|)

FUNCTION gcdRec(ua, ub):
    IF ub == 0 THEN
        RETURN ua
    END IF
    RETURN gcdRec(ub, ua mod ub)
END FUNCTION
```
- **Kompleksitas Waktu:** $O(\log(\min(|a|, |b|)))$ per pasangan; $O(n \cdot \log(\min(a, b)))$ untuk $n$ rekam medis.
- **Kompleksitas Ruang:** $O(\log(\min(|a|, |b|)))$ karena setiap pemanggilan rekursif menyimpan *activation record* pada *call stack*.

#### C. Penanganan Kasus Tepi (*Edge Cases*)
- `a = 0, b = 0`: mengembalikan `FPB = 0` dan menandai rasio `0 : 0 (tidak terdefinisi)` tanpa terjadi *division by zero*.
- Salah satu bernilai `0`: mengembalikan nilai absolut komponen lainnya (`GCD(a, 0) = |a|`).
- Bilangan negatif dan batas `math.MinInt64` (`-9223372036854775808`): dinormalisasi terlebih dahulu ke `uint64` dengan rumus `uint64(-(n + 1)) + 1` sehingga bebas *integer overflow* dan *panic*.

---

## 5. Hasil Pengujian dan Grafik Perbandingan Running Time

### 5.1 Lingkungan Pengujian
*(Sesuaikan dengan spesifikasi perangkat yang digunakan saat mengambil data)*
- **Bahasa & Compiler:** Go `1.24.0`
- **Sistem Operasi & Arsitektur:** `[Isi OS & CPU, mis. macOS Apple Silicon / Windows 11 Intel i5]`
- **Metode Pengukuran:** Paket standar `time` (`time.Now()` / `time.Since()`), dilakukan *warmup* awal dan pengambilan **median dari 7 trials** per titik *input size* (dengan *adaptive inner batching* untuk $n$ kecil agar bebas dari kesalahan kuantisasi *timer*).
- **Variasi Input Size ($n$):** `1, 10, 50, 100, 500, 1000, 5000, 10000`

### 5.2 Tabel Perbandingan Running Time

#### Tabel 1 — Skenario Kasus Normal (*Average Case* / Rekam Medis)
*(Salin data dari tombol **"Ekspor Tabel CSV"** pada aplikasi web)*

| Input Size ($n$) | Iteratif Median | Iteratif (ns/rec) | Rekursif Median | Rekursif (ns/rec) | Rata-rata Langkah Modulo | Rasio (Rek / Itr) |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 10 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 50 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 100 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 500 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 1.000 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 5.000 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| 10.000 | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` | `[isi]` |

#### Tabel 2 — Skenario *Best Case* (Kelipatan Langsung, 1 Langkah Modulo) & *Worst Case* (Pasangan Fibonacci — Teorema Lamé)
*(Isi ringkasan perbandingan dari mode Best Case dan Worst Case di aplikasi)*

| Skenario | Input Size ($n$) | Rata-rata Langkah Modulo | Iteratif Median | Rekursif Median | Rasio (Rek / Itr) |
|---|---:|---:|---:|---:|---:|
| Best Case (`a mod b = 0`) | 10.000 | 1,00 | `[isi]` | `[isi]` | `[isi]` |
| Normal Case (Rekam Medis) | 10.000 | `[isi]` | `[isi]` | `[isi]` | `[isi]` |
| Worst Case (Fibonacci `F(80..92)`) | 10.000 | `~85,00` | `[isi]` | `[isi]` | `[isi]` |

### 5.3 Grafik Perbandingan Running Time
*(Gunakan tombol **"Unduh Grafik PNG"** di aplikasi web untuk masing-masing skenario lalu tempelkan di sini)*

1. **Grafik Kasus Normal:**
   `![Grafik Running Time Kasus Normal](path/ke/grafik-gcd-normal.png)`
2. **Grafik Best Case:**
   `![Grafik Running Time Best Case](path/ke/grafik-gcd-best.png)`
3. **Grafik Worst Case (Pasangan Fibonacci):**
   `![Grafik Running Time Worst Case](path/ke/grafik-gcd-worst.png)`

---

## 6. Analisis Perbandingan Kedua Algoritma

### 6.1 Analisis Teoretis (Asimtotik)
- Pada setiap 2 iterasi Algoritma Euclidean, nilai bilangan yang lebih besar berkurang minimal setengahnya ($a \bmod b < a / 2$). Akibatnya jumlah operasi modulo berbanding lurus dengan jumlah digit/bit masukan:
  $$T_{\text{single}}(a, b) = O(\log(\min(a, b)))$$
- Untuk memproses kumpulan data rekam medis berukuran $n$ pasangan dosis/frekuensi:
  $$T_{\text{batch}}(n) = O(n \cdot \log(\min(a, b)))$$
- Karena nilai dosis/frekuensi medis memiliki batas atas yang konstan atau 64-bit, terhadap pertumbuhan jumlah rekam medis $n$, kurva *running time* tumbuh secara **linear terhadap $n$** dengan kemiringan (*slope*) yang ditentukan oleh rata-rata jumlah langkah modulo (`Best < Normal << Worst`).

### 6.2 Analisis Kasus Terbaik (*Best Case*) vs. Kasus Terburuk (*Worst Case*)
- **Best Case ($O(1)$ per pasangan):** Terjadi ketika `b == 0` atau `a % b == 0` (dosis merupakan kelipatan langsung dari frekuensi). Jumlah langkah modulo tepat `1`, sehingga total waktu untuk $n$ data adalah $O(n)$ dengan konstanta terkecil.
- **Worst Case ($O(\log_\varphi(\min(a, b)))$ per pasangan — Teorema Lamé):** Terjadi pada pasangan bilangan Fibonacci berurutan $(F_k, F_{k-1})$, karena setiap operasi modulo hanya menurunkan indeks sebesar 1: $F_k \bmod F_{k-1} = F_{k-2}$. Untuk rentang `int64` maksimum ($F_{92} = 7.540.113.804.746.346.429$ dan $F_{91} = 4.660.046.610.375.530.309$), dibutuhkan tepat **90 langkah modulo** per pasangan.

### 6.3 Perbandingan Empiris: Iteratif vs. Rekursif (*Call Stack & Overhead*)
1. **Orde Pertumbuhan Sama, Faktor Konstanta Berbeda:** Baik iteratif maupun rekursif memiliki kelas kompleksitas waktu asimtotik yang identik ($O(\log(\min(a, b)))$), sehingga keduanya membentuk tren grafik dengan pola pertumbuhan yang sama.
2. **Overhead Pemanggilan Fungsi & Call Stack:** Versi rekursif selalu lebih lambat secara konstanta dibandingkan versi iteratif karena setiap langkah modulo memerlukan *push/pop stack frame*, penyimpanan alamat kembali (*return address*), dan transfer parameter antar pemanggilan fungsi. Go sendiri tidak menerapkan *Tail-Call Optimization (TCO)* secara otomatis.
3. **Pengaruh Kedalaman Rekursi:** Pada *Best Case* (1 langkah) selisih iteratif dan rekursif relatif kecil, sedangkan pada *Worst Case* (Fibonacci `F(80..92)`, ~80–90 pemanggilan rekursif bertingkat per record), selisih *running time* melebar secara signifikan dan menegaskan keunggulan pendekatan iteratif.
4. **Efisiensi Memori & Keamanan:** Iteratif menggunakan memori $O(1)$ dan kebal terhadap pertumbuhan *stack*, sehingga direkomendasikan untuk implementasi produksi sistem informasi rumah sakit, sedangkan rekursif unggul pada keterbacaan matematis.

---

## 7. Referensi

1. Cormen, T. H., Leiserson, C. E., Rivest, R. L., & Stein, C. (2022). *Introduction to Algorithms* (4th ed., Chapter 31: Number-Theoretic Algorithms — Euclid's Algorithm). MIT Press.
2. Knuth, D. E. (1997). *The Art of Computer Programming, Volume 2: Seminumerical Algorithms* (3rd ed., Section 4.5.2–4.5.3: Analysis of Euclid's Algorithm & Lamé's Theorem). Addison-Wesley.
3. Levitin, A. (2012). *Introduction to the Design and Analysis of Algorithms* (3rd ed.). Pearson.
4. Prasad, P. (2024). *Healthcare Dataset*. Kaggle. Tersedia di: https://www.kaggle.com/datasets/prasad22/healthcare-dataset
5. World Health Organization (WHO). *Global Health Observatory (GHO) Data Repository*. Tersedia di: https://www.who.int/data/gho
6. The Go Programming Language Documentation — `time` package. Tersedia di: https://pkg.go.dev/time
