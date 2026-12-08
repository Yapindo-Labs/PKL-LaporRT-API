package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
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

func TestCategoryEndpoints(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	dbFile := filepath.Join(t.TempDir(), "test_categories.db")
	t.Setenv("DB_PATH", dbFile)
	t.Setenv("JWT_SECRET", "test-secret-jwt-laporrt-2026")
	t.Setenv("CORS_ALLOWED_ORIGINS", "http://localhost:3000")

	cfg := config.Load()
	db, err := config.NewSQLite(cfg)
	if err != nil {
		t.Fatalf("gagal membuka sqlite test: %v", err)
	}
	defer db.Close()

	if err := config.RunMigrations(db, migrationsDir); err != nil {
		t.Fatalf("gagal migrasi sqlite test: %v", err)
	}

	// Seed kategori awal (mensimulasikan eksekusi cmd/seed)
	for _, name := range []string{"Infrastruktur & Jalan", "Kebersihan & Sampah", "Keamanan & Ronda"} {
		if _, err := db.Exec(`
			INSERT INTO categories (name, is_active, created_at, updated_at)
			VALUES (?, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		`, name); err != nil {
			t.Fatalf("gagal seed kategori '%s': %v", name, err)
		}
	}

	router := newRouter(cfg, db)

	doReq := func(method, path, token string, body any) *httptest.ResponseRecorder {
		var reqBody []byte
		if body != nil {
			reqBody, _ = json.Marshal(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(reqBody))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// 1. Register & login resident
	doReq(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name":         "Warga Test",
		"house_number": "A-01",
		"username":     "warga.cat",
		"password":     "password123",
	})
	resLogin := doReq(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "warga.cat",
		"password": "password123",
	})
	var residentAuth struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resLogin.Body.Bytes(), &residentAuth); err != nil || residentAuth.Data.Token == "" {
		t.Fatalf("gagal login resident: %s", resLogin.Body.String())
	}
	residentToken := residentAuth.Data.Token

	// 2. Register, ubah role menjadi admin di DB, lalu login admin
	doReq(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
		"name":         "Admin Test",
		"house_number": "A-02",
		"username":     "admin.cat",
		"password":     "password123",
	})
	if _, err := db.Exec(`UPDATE users SET role = 'admin' WHERE username = 'admin.cat'`); err != nil {
		t.Fatalf("gagal set role admin: %v", err)
	}
	adminLogin := doReq(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
		"username": "admin.cat",
		"password": "password123",
	})
	var adminAuth struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(adminLogin.Body.Bytes(), &adminAuth); err != nil || adminAuth.Data.Token == "" {
		t.Fatalf("gagal login admin: %s", adminLogin.Body.String())
	}
	adminToken := adminAuth.Data.Token

	// 3. Rename kategori seed ID 3 lalu jalankan RunMigrations lagi -> jumlah kategori tidak boleh bertambah
	recRenameSeed := doReq(http.MethodPatch, "/api/v1/categories/3", adminToken, map[string]string{
		"name": "Keamanan Lingkungan",
	})
	if recRenameSeed.Code != http.StatusOK {
		t.Fatalf("expected 200 OK when renaming seed category, got %d (%s)", recRenameSeed.Code, recRenameSeed.Body.String())
	}

	if err := config.RunMigrations(db, migrationsDir); err != nil {
		t.Fatalf("gagal menjalankan ulang RunMigrations: %v", err)
	}

	recAfterRestart := doReq(http.MethodGet, "/api/v1/categories", adminToken, nil)
	var afterRestart struct {
		Data []struct {
			ID   int64  `json:"id"`
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recAfterRestart.Body.Bytes(), &afterRestart); err != nil {
		t.Fatalf("gagal parse GET categories setelah RunMigrations ulang: %v", err)
	}
	if len(afterRestart.Data) != 3 {
		t.Fatalf("expected 3 categories after RunMigrations re-run, got %d", len(afterRestart.Data))
	}

	// 4. Warga memanggil POST & PATCH -> wajib 403 Forbidden
	recPostResident := doReq(http.MethodPost, "/api/v1/categories", residentToken, map[string]string{
		"name": "Fasilitas Umum",
	})
	if recPostResident.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for resident POST, got %d (%s)", recPostResident.Code, recPostResident.Body.String())
	}

	recPatchResident := doReq(http.MethodPatch, "/api/v1/categories/1", residentToken, map[string]string{
		"name": "Ubah oleh Warga",
	})
	if recPatchResident.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for resident PATCH, got %d (%s)", recPatchResident.Code, recPatchResident.Body.String())
	}

	// 5. Admin POST kategori baru -> 201 Created
	recCreate := doReq(http.MethodPost, "/api/v1/categories", adminToken, map[string]string{
		"name": "Fasilitas Umum",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for admin POST, got %d (%s)", recCreate.Code, recCreate.Body.String())
	}
	var created struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &created); err != nil || created.Data.ID == 0 {
		t.Fatalf("gagal parse response create category: %s", recCreate.Body.String())
	}
	createdIDStr := strconv.FormatInt(created.Data.ID, 10)

	// 6. Duplikat nama beda huruf besar/kecil (case-insensitive) -> 409 Conflict
	recDup := doReq(http.MethodPost, "/api/v1/categories", adminToken, map[string]string{
		"name": "fasilitas umum",
	})
	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for case-insensitive duplicate name, got %d (%s)", recDup.Code, recDup.Body.String())
	}

	// 7. PATCH payload kosong {} -> 400 Bad Request
	recEmptyPatch := doReq(http.MethodPatch, "/api/v1/categories/"+createdIDStr, adminToken, map[string]any{})
	if recEmptyPatch.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for empty PATCH payload, got %d (%s)", recEmptyPatch.Code, recEmptyPatch.Body.String())
	}

	// 8. PATCH ID tidak ditemukan -> 404 Not Found
	recNotFound := doReq(http.MethodPatch, "/api/v1/categories/99999", adminToken, map[string]string{
		"name": "Kategori Tidak Ada",
	})
	if recNotFound.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found for unknown category ID, got %d (%s)", recNotFound.Code, recNotFound.Body.String())
	}

	// 9. Admin nonaktifkan kategori baru -> 200 OK
	recDeactivate := doReq(http.MethodPatch, "/api/v1/categories/"+createdIDStr, adminToken, map[string]any{
		"is_active": false,
	})
	if recDeactivate.Code != http.StatusOK {
		t.Fatalf("expected 200 OK when deactivating category, got %d (%s)", recDeactivate.Code, recDeactivate.Body.String())
	}

	// 10. GET /categories: warga hanya lihat kategori aktif, admin lihat semua
	recGetResident := doReq(http.MethodGet, "/api/v1/categories", residentToken, nil)
	if recGetResident.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for resident GET categories, got %d (%s)", recGetResident.Code, recGetResident.Body.String())
	}
	var listResident struct {
		Data []struct {
			ID       int64 `json:"id"`
			IsActive bool  `json:"is_active"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recGetResident.Body.Bytes(), &listResident); err != nil {
		t.Fatalf("gagal parse GET categories resident: %v", err)
	}
	for _, c := range listResident.Data {
		if !c.IsActive || c.ID == created.Data.ID {
			t.Fatalf("warga tidak boleh melihat kategori nonaktif (id=%d)", c.ID)
		}
	}

	recGetAdmin := doReq(http.MethodGet, "/api/v1/categories", adminToken, nil)
	if recGetAdmin.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for admin GET categories, got %d (%s)", recGetAdmin.Code, recGetAdmin.Body.String())
	}
	var listAdmin struct {
		Data []struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recGetAdmin.Body.Bytes(), &listAdmin); err != nil {
		t.Fatalf("gagal parse GET categories admin: %v", err)
	}
	if len(listAdmin.Data) != len(listResident.Data)+1 {
		t.Fatalf("admin seharusnya melihat semua kategori termasuk yang nonaktif (admin=%d, resident=%d)", len(listAdmin.Data), len(listResident.Data))
	}
}