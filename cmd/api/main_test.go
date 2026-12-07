package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/config"
)

func TestCORSWildcardAndForeignOriginRejected(t *testing.T) {
	t.Setenv("CORS_ALLOWED_ORIGINS", "*")
	cfgWildcard := config.Load()
	if len(cfgWildcard.CORSAllowedOrigins) != 0 {
		t.Fatalf("expected empty CORSAllowedOrigins when env is *, got %v", cfgWildcard.CORSAllowedOrigins)
	}

	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000,*")
	cfg := config.Load()
	router := newRouter(cfg, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected empty Access-Control-Allow-Origin for foreign origin, got %q", got)
	}
}

func TestAuthAndProfileFlow(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "test_lapor_rt.db")
	t.Setenv("DB_PATH", dbFile)
	t.Setenv("JWT_SECRET", "test-secret-jwt-laporrt-2026")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")

	cfg := config.Load()
	db, err := config.NewSQLite(cfg)
	if err != nil {
		t.Fatalf("gagal membuka sqlite test: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db, filepath.Join("..", "..", "migrations")); err != nil {
		t.Fatalf("gagal migrasi sqlite test: %v", err)
	}

	router := newRouter(cfg, db)

	// 1. Register dengan password 73 byte -> wajib 400 Bad Request
	longPass := strings.Repeat("a", 73)
	regTooLongBody := `{"name":"Test Long","house_number":"A-01","username":"user.long","password":"` + longPass + `"}`
	reqTooLong := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regTooLongBody))
	recTooLong := httptest.NewRecorder()
	router.ServeHTTP(recTooLong, reqTooLong)
	if recTooLong.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for 73-byte password on register, got %d (%s)", recTooLong.Code, recTooLong.Body.String())
	}

	// 2. Register warga baru valid -> 201 Created
	regBody := `{"name":"Budi Santoso","house_number":"A-12","username":"budi.santoso","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regBody))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on register, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. Pastikan password tersimpan sebagai hash bcrypt di database ($2a$ / $2b$)
	var storedHash string
	if err := db.QueryRow(`SELECT password_hash FROM users WHERE username = 'budi.santoso'`).Scan(&storedHash); err != nil {
		t.Fatalf("gagal cek password_hash di db: %v", err)
	}
	if !strings.HasPrefix(storedHash, "$2") {
		t.Fatalf("expected bcrypt hash in database, got %q", storedHash)
	}

	// 4. Register ulang dengan username yang sama -> 409 Conflict
	reqDup := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(regBody))
	recDup := httptest.NewRecorder()
	router.ServeHTTP(recDup, reqDup)
	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict on duplicate username, got %d (%s)", recDup.Code, recDup.Body.String())
	}

	// 5. Login -> 200 OK & dapat token JWT
	loginBody := `{"username":"budi.santoso","password":"password123"}`
	reqLogin := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(loginBody))
	recLogin := httptest.NewRecorder()
	router.ServeHTTP(recLogin, reqLogin)
	if recLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on login, got %d (%s)", recLogin.Code, recLogin.Body.String())
	}

	var loginResp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recLogin.Body.Bytes(), &loginResp); err != nil || loginResp.Data.Token == "" {
		t.Fatalf("expected non-empty token on login, body: %s", recLogin.Body.String())
	}

	// 6. GET /api/v1/me dengan Bearer token -> 200 OK
	reqMe := httptest.NewRequest(http.MethodGet, "/api/v1/me", nil)
	reqMe.Header.Set("Authorization", "Bearer "+loginResp.Data.Token)
	recMe := httptest.NewRecorder()
	router.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on GET /me, got %d (%s)", recMe.Code, recMe.Body.String())
	}

	// 7. PUT /api/v1/me/password dengan new_password 73 byte -> wajib 400 Bad Request
	pwTooLongBody := `{"old_password":"password123","new_password":"` + longPass + `"}`
	reqPwTooLong := httptest.NewRequest(http.MethodPut, "/api/v1/me/password", bytes.NewBufferString(pwTooLongBody))
	reqPwTooLong.Header.Set("Authorization", "Bearer "+loginResp.Data.Token)
	recPwTooLong := httptest.NewRecorder()
	router.ServeHTTP(recPwTooLong, reqPwTooLong)
	if recPwTooLong.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for 73-byte new_password, got %d (%s)", recPwTooLong.Code, recPwTooLong.Body.String())
	}

	// 8. PUT /api/v1/me/password valid -> 200 OK
	pwBody := `{"old_password":"password123","new_password":"passwordBaru456"}`
	reqPw := httptest.NewRequest(http.MethodPut, "/api/v1/me/password", bytes.NewBufferString(pwBody))
	reqPw.Header.Set("Authorization", "Bearer "+loginResp.Data.Token)
	recPw := httptest.NewRecorder()
	router.ServeHTTP(recPw, reqPw)
	if recPw.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on PUT /me/password, got %d (%s)", recPw.Code, recPw.Body.String())
	}
}