# PKL-LaporRT-API

Backend REST API untuk aplikasi **LaporRT**.

## Tech Stack
- **Language:** Go
- **Router & Middleware:** `github.com/go-chi/chi/v5`, `github.com/go-chi/cors`
- **Database:** SQLite (`modernc.org/sqlite`)
- **Config:** `github.com/joho/godotenv`

## Struktur Folder
```text
├── cmd/
│   ├── api/
│   │   └── main.go            # Entry point HTTP server & routing (/api/v1)
│   └── seed/
│       └── main.go            # Eksekusi migrasi SQL & seeder akun admin
├── internal/
│   ├── config/
│   │   ├── config.go          # Loader environment (.env) & validasi konfigurasi
│   │   └── database.go        # Koneksi database SQLite
│   ├── handler/               # HTTP handler
│   ├── middleware/            # Middleware autentikasi & otorisasi
│   ├── model/                 # Struct domain & DTO
│   ├── repository/            # Query database
│   └── service/               # Business logic
├── migrations/                # File migrasi database SQL
├── docs/                      # Dokumentasi teknis / API
├── pkg/
│   └── response/
│       └── response.go        # Helper standar JSON ({"data": ...}) & error response
├── .env.example               # Template variabel environment
├── go.mod
└── go.sum
```

## Menyiapkan & Menjalankan Project dari Nol

1. Salin berkas template environment `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
2. Buka berkas `.env` dan sesuaikan nilainya (pastikan `JWT_SECRET` dan `ADMIN_PASSWORD` sudah diganti dari nilai contoh serta `ADMIN_PASSWORD` minimal 8 karakter).
3. Jalankan perintah berikut untuk mengeksekusi migrasi SQL (5 tabel) sekaligus membuat akun admin:
   ```bash
   go run ./cmd/seed
   ```
   *(Gunakan `go run ./cmd/seed -reset` jika ingin menghapus database lama dan membuat ulang dari awal.)*
4. Jalankan server API:
   ```bash
   go run ./cmd/api
   ```
5. Pastikan server berjalan normal dengan mengakses `GET http://localhost:8080/api/v1/health`.