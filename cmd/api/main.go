package main

import (
	"database/sql"
	"log"
	"net/http"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/config"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/handler"
	appMiddleware "github.com/Yapindo-Labs/PKL-LaporRT-API/internal/middleware"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/service"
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

	if err := config.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("Gagal menjalankan migrasi SQL: %v", err)
	}
	log.Printf("Database SQLite berhasil terhubung (%s)\n", cfg.DBPath)

	r := newRouter(cfg, db)

	addr := ":" + cfg.AppPort
	log.Printf("Server berjalan di http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func newRouter(cfg *config.Config, db *sql.DB) http.Handler {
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

	var authHandler *handler.AuthHandler
	var categoryHandler *handler.CategoryHandler
	var complaintHandler *handler.ComplaintHandler
	var statsHandler *handler.StatsHandler

	if db != nil {
		userRepo := repository.NewUserRepository(db)
		authService := service.NewAuthService(userRepo, cfg.JWTSecret)
		authHandler = handler.NewAuthHandler(authService)

		categoryRepo := repository.NewCategoryRepository(db)
		categoryService := service.NewCategoryService(categoryRepo)
		categoryHandler = handler.NewCategoryHandler(categoryService)

		complaintRepo := repository.NewComplaintRepository(db)
		complaintService := service.NewComplaintService(complaintRepo)
		complaintHandler = handler.NewComplaintHandler(complaintService)

		statsRepo := repository.NewStatsRepository(db)
		statsService := service.NewStatsService(statsRepo)
		statsHandler = handler.NewStatsHandler(statsService)
	}

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
			response.JSON(w, http.StatusOK, "ok")
		})

		if authHandler != nil {
			r.Post("/auth/register", authHandler.Register)
			r.Post("/auth/login", authHandler.Login)

			// Group untuk Warga & Admin (Auth required)
			r.Group(func(r chi.Router) {
				r.Use(appMiddleware.Authenticate(cfg.JWTSecret))
				r.Use(appMiddleware.RequireRoles("", "resident", "admin"))

				r.Get("/me", authHandler.Me)
				r.Put("/me/password", authHandler.UpdatePassword)

				if categoryHandler != nil {
					r.Get("/categories", categoryHandler.GetAll)
				}
				if complaintHandler != nil {
					r.Get("/complaints", complaintHandler.List)
					r.Get("/complaints/{id}", complaintHandler.GetByID)
					r.Get("/complaints/{id}/responses", complaintHandler.ListResponses)
					r.Post("/complaints/{id}/responses", complaintHandler.CreateResponse)
				}
			})

			// Group khusus Admin untuk kelola kategori
			if categoryHandler != nil {
				r.Group(func(r chi.Router) {
					r.Use(appMiddleware.Authenticate(cfg.JWTSecret))
					r.Use(appMiddleware.RequireRoles("Hanya admin yang dapat mengelola kategori", "admin"))

					r.Post("/categories", categoryHandler.Create)
					r.Patch("/categories/{id}", categoryHandler.Update)
				})
			}

			// Group khusus Admin untuk statistik pengaduan
			if statsHandler != nil {
				r.Group(func(r chi.Router) {
					r.Use(appMiddleware.Authenticate(cfg.JWTSecret))
					r.Use(appMiddleware.RequireRoles("Hanya admin yang dapat melihat statistik", "admin"))

					r.Get("/admin/stats", statsHandler.GetStats)
				})
			}

			// Group khusus Warga untuk membuat pengaduan
			if complaintHandler != nil {
				r.Group(func(r chi.Router) {
					r.Use(appMiddleware.Authenticate(cfg.JWTSecret))
					r.Use(appMiddleware.RequireRoles("Hanya warga yang dapat membuat pengaduan", "resident"))

					r.Post("/complaints", complaintHandler.Create)
				})

				// Group khusus Warga untuk mengubah pengaduan miliknya
				r.Group(func(r chi.Router) {
					r.Use(appMiddleware.Authenticate(cfg.JWTSecret))
					r.Use(appMiddleware.RequireRoles("Admin tidak dapat mengubah isi pengaduan warga", "resident"))

					r.Patch("/complaints/{id}", complaintHandler.Update)
				})

				// Group khusus Admin untuk mengubah status pengaduan
				r.Group(func(r chi.Router) {
					r.Use(appMiddleware.Authenticate(cfg.JWTSecret))
					r.Use(appMiddleware.RequireRoles("Hanya admin yang dapat mengubah status pengaduan", "admin"))

					r.Patch("/complaints/{id}/status", complaintHandler.UpdateStatus)
				})
			}
		}
	})

	return r
}