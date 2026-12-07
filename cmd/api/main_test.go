package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/config"
)

func TestCORSWildcardAndForeignOriginRejected(t *testing.T) {
	// 1. Pastikan jika CORS_ALLOWED_ORIGINS=* di .env, daftar origin menjadi kosong
	// sehingga ditolak oleh validasi startup di main().
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	cfgWildcard := config.Load()
	if len(cfgWildcard.CORSAllowedOrigins) != 0 {
		t.Fatalf("expected empty CORSAllowedOrigins when env is *, got %v", cfgWildcard.CORSAllowedOrigins)
	}

	// 2. Pastikan router dengan origin frontend resmi maupun hasil filter wildcard
	// tidak memberikan header Access-Control-Allow-Origin ke origin asing.
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,*")
	cfg := config.Load()
	router := newRouter(cfg)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected empty Access-Control-Allow-Origin for foreign origin, got %q", got)
	}
}