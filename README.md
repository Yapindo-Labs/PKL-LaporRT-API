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
│   └── api/
│       └── main.go            # Entry point HTTP server & routing (/api/v1)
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

## Menyiapkan & Membuat Ulang Database Lokal

1. Pastikan variabel `DB_PATH` dan kredensial admin (`ADMIN_NAME`, `ADMIN_USERNAME`, `ADMIN_HOUSE_NUMBER`, `ADMIN_PASSWORD`) sudah diisi di berkas `.env`.
2. Jalankan perintah berikut untuk mengeksekusi migrasi SQL (5 tabel) sekaligus membuat akun admin:
   ```bash
   go run ./cmd/seed