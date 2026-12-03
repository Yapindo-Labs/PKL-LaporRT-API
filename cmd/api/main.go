package main

import (
	"log"
	"net/http"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/config"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	cfg := config.Load()

	db, err := config.NewSQLite(cfg)
	if err != nil {
		log.Fatalf("Gagal konek ke database SQLite: %v", err)
	}
	defer db.Close()
	log.Printf("Database SQLite berhasil terhubung (%s)\n", cfg.DBPath)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			response.JSON(w, http.StatusOK, map[string]string{
				"status":  "ok",
				"message": "LaporRT API is running",
			})
		})
	})

	addr := ":" + cfg.AppPort
	log.Printf("Server berjalan di http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}
