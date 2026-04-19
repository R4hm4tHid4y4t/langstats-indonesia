# 🇮🇩 LangStats Indonesia

> **Tugas Pertemuan 6** — Popular Programming Languages in Indonesia  
> Demonstrasi keunggulan **Golang** sebagai bahasa pemrograman modern

---

## 📖 Deskripsi

**LangStats Indonesia** adalah program CLI + REST API berbasis **Go (Golang)** yang menampilkan perbandingan bahasa pemrograman populer di Indonesia (Golang, Python, Java) sesuai materi kuliah Pertemuan 6.

Program ini sengaja dibuat menggunakan Go untuk sekaligus **membuktikan** keunggulan-keunggulan Golang yang dibahas di slide:

| Fitur Go | Bukti di Program Ini |
|---|---|
| ⚡ Fast compilation | `go build` selesai dalam < 2 detik |
| 🔀 Goroutines & Channels | Mode `benchmark` — 8 goroutine paralel |
| 📦 Single binary | `go build` → satu file tanpa runtime |
| 🌐 Built-in HTTP server | Mode `server` — REST API tanpa library eksternal |
| 📋 Built-in JSON | `encoding/json` — serialisasi otomatis |

---

## 📸 Demo

### 1. Stats — Tabel Perbandingan
```bash
go run main.go stats
```
> Output terminal tersedia di: `assets/Stats (Tabel Perbandingan).txt`

---

### 2. Benchmark — Goroutine Demo
```bash
go run main.go benchmark
```
> Output terminal tersedia di: `assets/Benchmark (Demo Goroutine).txt`

> 8 worker × 10 tasks = 80 tasks selesai dalam ~48ms karena semua goroutine berjalan **bersamaan**.

---

### 3. Why Go
```bash
go run main.go why-go
```
> Output terminal tersedia di: `assets/Why Go.txt`

---

### 4. Server — REST API

> ⚠️ **Catatan:** Port default 8080 sedang dipakai aplikasi lain, sehingga server dijalankan di port **9090**.  
> Lihat: `assets/Server (REST API)/Keterangan.txt`

```bash
go run main.go server 9090
```
> Output terminal tersedia di: `assets/Server (REST API)/Server 9090.txt`

**Curl request:**
> `assets/Server (REST API)/curl 1.txt` — request ke `/api/languages`  
> `assets/Server (REST API)/curl 2.txt` — request ke `/api/compare`

**Tampilan di browser:**

`/api/languages`
![Endpoint Browser 1](assets/Server%20(REST%20API)/Endpoint%20Browser%201.png)

`/api/compare`
![Endpoint Browser 2](assets/Server%20(REST%20API)/Endpoint%20Browser%202.png)

`/health`
![Endpoint Browser 3](assets/Server%20(REST%20API)/Endpoint%20Browser%203.png)

---

## 🚀 Cara Menjalankan

### Prerequisites

- [Go](https://go.dev/dl/) versi 1.21 atau lebih baru

### Clone & Run

```bash
git clone https://github.com/<username>/langstats-indonesia.git
cd langstats-indonesia

go run main.go help
```

---

## 📋 Daftar Perintah

```
go run main.go [command]
```

| Command | Deskripsi |
|---|---|
| `stats` | Tabel perbandingan bahasa + bar chart skor |
| `benchmark` | Demo goroutine concurrency (8 worker paralel) |
| `server [port]` | Jalankan REST API server (default: 8080) |
| `why-go` | Rangkuman kenapa Go cocok untuk developer Indonesia |
| `help` | Tampilkan bantuan |

---

## 🌐 REST API Endpoints

| Method | Endpoint | Deskripsi |
|---|---|---|
| GET | `/health` | Health check |
| GET | `/api/languages` | Semua data bahasa (JSON) |
| GET | `/api/languages/golang` | Data spesifik Golang |
| GET | `/api/languages/python` | Data spesifik Python |
| GET | `/api/languages/java` | Data spesifik Java |
| GET | `/api/compare` | Tabel perbandingan (JSON) |

**Contoh request:**
```bash
curl http://localhost:9090/api/languages
curl http://localhost:9090/api/languages/golang
curl http://localhost:9090/api/compare
```

---

## 🏗️ Build Binary

```bash
# Build untuk OS saat ini
go build -o langstats.exe .

# Jalankan binary
./langstats.exe stats
```

> 💡 **Single binary** — tidak perlu install runtime di server target!

---

## 📁 Struktur Proyek

```
langstats-indonesia/
├── assets/
│   ├── Server (REST API)/
│   │   ├── curl 1.txt
│   │   ├── curl 2.txt
│   │   ├── Endpoint Browser 1.png
│   │   ├── Endpoint Browser 2.png
│   │   ├── Endpoint Browser 3.png
│   │   ├── Keterangan.txt
│   │   └── Server 9090.txt
│   ├── Benchmark (Demo Goroutine).txt
│   ├── Stats (Tabel Perbandingan).txt
│   └── Why Go.txt
├── main.go
├── go.mod
└── README.md
```

---

## 🧩 Konsep Go yang Didemonstrasikan

### Goroutines
```go
for i := 1; i <= 8; i++ {
    wg.Add(1)
    go fakeWork(i, tasks, &wg, results) // "go" keyword = spawn goroutine
}
```

### Channels
```go
results := make(chan BenchResult, 8) // buffered channel
results <- BenchResult{...}          // send
res := <-results                     // receive
```

### Built-in HTTP Server
```go
http.HandleFunc("/api/languages", handler)
http.ListenAndServe(":9090", nil) // tanpa library eksternal!
```

### JSON Serialization
```go
type Language struct {
    Name string `json:"name"`
}
json.NewEncoder(w).Encode(lang) // otomatis jadi JSON
```

---

## 🏢 Perusahaan Indonesia yang Menggunakan Go

| Perusahaan | Penggunaan |
|---|---|
| **Gojek** | Core backend services, payment |
| **Tokopedia** | Microservices, recommendation engine |
| **Grab** | Real-time ride matching |
| **Halodoc** | Telemedicine API |
| **Kumparan** | Content delivery |
| **Ruangguru** | Learning platform backend |

---

## 📚 Referensi

- [Go Official Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- Slide Pertemuan 6: *Popular Programming Languages in Indonesia — Focus on the Advantages of Golang*

---

## 👨‍💻 Dibuat dengan ❤️ dan Go

```
"Go is designed for the kind of software Google builds:
 large, distributed, written by many engineers." — Rob Pike
```