package main

import (
	"log"
	"net/http"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/config"
	appMiddleware "github.com/Yapindo-Labs/PKL-LaporRT-API/internal/middleware"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
)

const defaultJWTSecretPlaceholder = "ganti_dengan_secret_acak_yang_panjang"

func main() {
	cfg := config.Load()

	if cfg.JWTSecret == "" || cfg.JWTSecret == defaultJWTSecretPlaceholder {
		log.Fatal("JWT_SECRET wajib diisi di file .env dan tidak boleh menggunakan nilai contoh dari .env.example")
	}
	if len(cfg.CORSAllowedOrigins) == 0 {
		log.Fatal("CORS_ALLOWED_ORIGINS wajib berisi origin frontend, bukan *")
	}

	db, err := config.NewSQLite(cfg)
	if err != nil {
		log.Fatalf("Gagal konek ke database SQLite: %v", err)
	}
	defer db.Close()
	log.Printf("Database SQLite berhasil terhubung (%s)\n", cfg.DBPath)

	r := newRouter(cfg)

	addr := ":" + cfg.AppPort
	log.Printf("Server berjalan di http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func newRouter(cfg *config.Config) http.Handler {
	r := chi.NewRouter()
	r.Use(appMiddleware.Logger)
	r.Use(appMiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "Endpoint tidak ditemukan")
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "Metode HTTP tidak diizinkan")
	})

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			response.JSON(w, http.StatusOK, "ok")
		})
	})

	return r
}