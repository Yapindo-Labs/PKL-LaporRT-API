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
	"time"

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

func TestListComplaintsEndpoints(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	dbFile := filepath.Join(t.TempDir(), "test_list_complaints.db")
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

	for _, name := range []string{"Infrastruktur & Jalan", "Kebersihan & Sampah"} {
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

	registerAndLogin := func(name, house, username string, isAdmin bool) string {
		doReq(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
			"name":         name,
			"house_number": house,
			"username":     username,
			"password":     "password123",
		})
		if isAdmin {
			if _, err := db.Exec(`UPDATE users SET role = 'admin' WHERE username = ?`, username); err != nil {
				t.Fatalf("gagal set role admin: %v", err)
			}
		}
		res := doReq(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"username": username,
			"password": "password123",
		})
		var auth struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &auth); err != nil || auth.Data.Token == "" {
			t.Fatalf("gagal login %s: %s", username, res.Body.String())
		}
		return auth.Data.Token
	}

	wargaAToken := registerAndLogin("Warga A", "A-01", "warga.a", false)
	wargaBToken := registerAndLogin("Warga B", "B-01", "warga.b", false)
	adminToken := registerAndLogin("Pak RT", "A-00", "admin.rt", true)

	// Buat 2 aduan oleh Warga A dan 1 aduan oleh Warga B
	if rec := doReq(http.MethodPost, "/api/v1/complaints", wargaAToken, map[string]any{
		"category_id": 1,
		"title":       "Lampu jalan gang 1 mati",
		"body":        "Mati sejak kemarin malam",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("gagal buat aduan 1: %d (%s)", rec.Code, rec.Body.String())
	}

	if rec := doReq(http.MethodPost, "/api/v1/complaints", wargaAToken, map[string]any{
		"category_id": 2,
		"title":       "Sampah menumpuk di blok A",
		"body":        "Belum diangkut petugas",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("gagal buat aduan 2: %d (%s)", rec.Code, rec.Body.String())
	}

	if rec := doReq(http.MethodPost, "/api/v1/complaints", wargaBToken, map[string]any{
		"category_id": 1,
		"title":       "Lampu taman depan blok B redup",
		"body":        "Perlu penggantian bohlam",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("gagal buat aduan 3: %d (%s)", rec.Code, rec.Body.String())
	}

	// 1. Validasi batas per_page > 50, page < 1, status invalid, dan raw query rusak (?q=%) -> 400 Bad Request
	invalidPaths := []string{
		"/api/v1/complaints?per_page=51",
		"/api/v1/complaints?per_page=0",
		"/api/v1/complaints?page=0",
		"/api/v1/complaints?status=invalid",
		"/api/v1/complaints?category_id=0",
		"/api/v1/complaints?q=%",
	}
	for _, path := range invalidPaths {
		rec := doReq(http.MethodGet, path, adminToken, nil)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 Bad Request for %s, got %d (%s)", path, rec.Code, rec.Body.String())
		}
	}

	type listResponse struct {
		Data []struct {
			ID         int64  `json:"id"`
			Title      string `json:"title"`
			Status     string `json:"status"`
			CategoryID int64  `json:"category_id"`
			User       struct {
				Name string `json:"name"`
			} `json:"user"`
		} `json:"data"`
		Meta struct {
			Page    int `json:"page"`
			PerPage int `json:"per_page"`
			Total   int `json:"total"`
		} `json:"meta"`
	}

	// 2. Isolasi Warga: Warga A hanya melihat 2 aduannya sendiri (terbaru di atas)
	recWargaA := doReq(http.MethodGet, "/api/v1/complaints", wargaAToken, nil)
	if recWargaA.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for Warga A list, got %d (%s)", recWargaA.Code, recWargaA.Body.String())
	}
	var respWargaA listResponse
	if err := json.Unmarshal(recWargaA.Body.Bytes(), &respWargaA); err != nil {
		t.Fatalf("gagal parse response Warga A: %v", err)
	}
	if respWargaA.Meta.Total != 2 || len(respWargaA.Data) != 2 {
		t.Fatalf("expected 2 complaints for Warga A, got total=%d len=%d", respWargaA.Meta.Total, len(respWargaA.Data))
	}
	if respWargaA.Data[0].Title != "Sampah menumpuk di blok A" {
		t.Fatalf("expected newest complaint first for Warga A, got %q", respWargaA.Data[0].Title)
	}

	// 3. Admin melihat semua aduan (total 3) dengan pagination per_page=2 dan urutan terbaru
	recAdminP1 := doReq(http.MethodGet, "/api/v1/complaints?page=1&per_page=2", adminToken, nil)
	if recAdminP1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for Admin page 1, got %d (%s)", recAdminP1.Code, recAdminP1.Body.String())
	}
	var respAdminP1 listResponse
	if err := json.Unmarshal(recAdminP1.Body.Bytes(), &respAdminP1); err != nil {
		t.Fatalf("gagal parse response Admin page 1: %v", err)
	}
	if respAdminP1.Meta.Total != 3 || respAdminP1.Meta.Page != 1 || respAdminP1.Meta.PerPage != 2 || len(respAdminP1.Data) != 2 {
		t.Fatalf("unexpected pagination meta/len on Admin page 1: meta=%+v len=%d", respAdminP1.Meta, len(respAdminP1.Data))
	}
	if respAdminP1.Data[0].Title != "Lampu taman depan blok B redup" {
		t.Fatalf("expected newest complaint across all users at index 0, got %q", respAdminP1.Data[0].Title)
	}

	// 4. Kombinasi filter status + category_id + q menghasilkan data dan meta.total yang sesuai
	recCombo := doReq(http.MethodGet, "/api/v1/complaints?page=1&per_page=10&status=pending&category_id=1&q=gang", adminToken, nil)
	if recCombo.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for combined filter, got %d (%s)", recCombo.Code, recCombo.Body.String())
	}
	var respCombo listResponse
	if err := json.Unmarshal(recCombo.Body.Bytes(), &respCombo); err != nil {
		t.Fatalf("gagal parse response combined filter: %v", err)
	}
	if respCombo.Meta.Total != 1 || len(respCombo.Data) != 1 || respCombo.Data[0].Title != "Lampu jalan gang 1 mati" {
		t.Fatalf("unexpected combined filter result: total=%d data=%+v", respCombo.Meta.Total, respCombo.Data)
	}

	// 5. Wildcard %25 di-escape sehingga tidak membocorkan seluruh data dan mengembalikan array kosong []
	recWildcard := doReq(http.MethodGet, "/api/v1/complaints?q=%25", adminToken, nil)
	if recWildcard.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for escaped wildcard query, got %d (%s)", recWildcard.Code, recWildcard.Body.String())
	}
	var respWildcard listResponse
	if err := json.Unmarshal(recWildcard.Body.Bytes(), &respWildcard); err != nil {
		t.Fatalf("gagal parse response wildcard: %v", err)
	}
	if respWildcard.Meta.Total != 0 || len(respWildcard.Data) != 0 || !strings.Contains(recWildcard.Body.String(), `"data":[]`) {
		t.Fatalf("expected empty slice [] and total=0 for q=%%25, got %s", recWildcard.Body.String())
	}
}

func TestComplaintResponsesEndpoints(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	dbFile := filepath.Join(t.TempDir(), "test_complaint_responses.db")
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

	if _, err := db.Exec(`
		INSERT INTO categories (name, is_active, created_at, updated_at)
		VALUES ('Infrastruktur & Jalan', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`); err != nil {
		t.Fatalf("gagal seed kategori: %v", err)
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

	registerAndLogin := func(name, house, username string, isAdmin bool) string {
		doReq(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
			"name":         name,
			"house_number": house,
			"username":     username,
			"password":     "password123",
		})
		if isAdmin {
			if _, err := db.Exec(`UPDATE users SET role = 'admin' WHERE username = ?`, username); err != nil {
				t.Fatalf("gagal set role admin: %v", err)
			}
		}
		res := doReq(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"username": username,
			"password": "password123",
		})
		var auth struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &auth); err != nil || auth.Data.Token == "" {
			t.Fatalf("gagal login %s: %s", username, res.Body.String())
		}
		return auth.Data.Token
	}

	wargaAToken := registerAndLogin("Budi Santoso", "A-12", "budi.resp", false)
	wargaBToken := registerAndLogin("Warga Lain", "B-05", "warga.lain", false)
	adminToken := registerAndLogin("Pak RT", "A-00", "admin.resp", true)

	// Warga A membuat 1 aduan
	recCreate := doReq(http.MethodPost, "/api/v1/complaints", wargaAToken, map[string]any{
		"category_id": 1,
		"title":       "Lampu jalan mati",
		"body":        "Lampu PJU depan blok A mati total",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("gagal buat aduan: %d (%s)", recCreate.Code, recCreate.Body.String())
	}
	var createdComplaint struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &createdComplaint); err != nil || createdComplaint.Data.ID == 0 {
		t.Fatalf("gagal parse ID aduan: %s", recCreate.Body.String())
	}
	complaintID := strconv.FormatInt(createdComplaint.Data.ID, 10)
	responsesPath := "/api/v1/complaints/" + complaintID + "/responses"

	// 1. Tanpa token -> 401 Unauthorized
	if rec := doReq(http.MethodGet, responsesPath, "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized without token on GET responses, got %d", rec.Code)
	}

	// 2. ID pengaduan tidak ditemukan -> 404 Not Found
	if rec := doReq(http.MethodGet, "/api/v1/complaints/99999/responses", adminToken, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found for unknown complaint ID, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 3. GET responses awal kosong mengembalikan array [] (bukan null)
	recEmpty := doReq(http.MethodGet, responsesPath, wargaAToken, nil)
	if recEmpty.Code != http.StatusOK || !strings.Contains(recEmpty.Body.String(), `"data":[]`) {
		t.Fatalf("expected 200 OK with empty array [], got %d (%s)", recEmpty.Code, recEmpty.Body.String())
	}

	// 4. Warga lain (Warga B) akses GET & POST responses aduan Warga A -> wajib 404 Not Found
	if rec := doReq(http.MethodGet, responsesPath, wargaBToken, nil); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found for other resident GET responses, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, responsesPath, wargaBToken, map[string]string{
		"message": "Ikut nimbrung aduan orang lain",
	}); rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found for other resident POST responses, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 5. POST dengan message kosong atau field tak dikenal -> 400 Bad Request
	if rec := doReq(http.MethodPost, responsesPath, wargaAToken, map[string]string{
		"message": "   ",
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for blank message, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, responsesPath, wargaAToken, map[string]any{
		"message": "Valid",
		"extra":   123,
	}); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 Bad Request for unknown JSON field, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 6. Warga A dan Admin mengirim tanggapan berurutan -> 201 Created
	recMsg1 := doReq(http.MethodPost, responsesPath, wargaAToken, map[string]string{
		"message": "Mohon segera dicek ya Pak RT.",
	})
	if recMsg1.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for resident response, got %d (%s)", recMsg1.Code, recMsg1.Body.String())
	}

	recMsg2 := doReq(http.MethodPost, responsesPath, adminToken, map[string]string{
		"message": "Baik Pak Budi, petugas segera meluncur.",
	})
	if recMsg2.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for admin response, got %d (%s)", recMsg2.Code, recMsg2.Body.String())
	}

	recMsg3 := doReq(http.MethodPost, responsesPath, wargaAToken, map[string]string{
		"message": "Terima kasih banyak Pak RT.",
	})
	if recMsg3.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for resident follow-up response, got %d (%s)", recMsg3.Code, recMsg3.Body.String())
	}

	// 7. GET responses menampilkan 3 tanggapan tersusun berdasarkan urutan waktu (terlama di atas)
	recList := doReq(http.MethodGet, responsesPath, wargaAToken, nil)
	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on GET responses, got %d (%s)", recList.Code, recList.Body.String())
	}
	var listResp struct {
		Data []struct {
			ID      int64  `json:"id"`
			Message string `json:"message"`
			User    struct {
				Name string `json:"name"`
				Role string `json:"role"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recList.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("gagal parse GET responses: %v", err)
	}
	if len(listResp.Data) != 3 {
		t.Fatalf("expected 3 responses, got %d", len(listResp.Data))
	}
	if listResp.Data[0].Message != "Mohon segera dicek ya Pak RT." || listResp.Data[0].User.Role != "resident" {
		t.Fatalf("urutan balasan pertama tidak sesuai: %+v", listResp.Data[0])
	}
	if listResp.Data[1].Message != "Baik Pak Budi, petugas segera meluncur." || listResp.Data[1].User.Role != "admin" {
		t.Fatalf("urutan balasan kedua tidak sesuai: %+v", listResp.Data[1])
	}
	if listResp.Data[2].Message != "Terima kasih banyak Pak RT." || listResp.Data[2].User.Role != "resident" {
		t.Fatalf("urutan balasan ketiga tidak sesuai: %+v", listResp.Data[2])
	}

	// 8. Ubah status aduan menjadi in_progress lalu done -> POST tanggapan baru wajib ditolak 409 Conflict
	statusPath := "/api/v1/complaints/" + complaintID + "/status"
	if rec := doReq(http.MethodPatch, statusPath, adminToken, map[string]string{"status": "in_progress"}); rec.Code != http.StatusOK {
		t.Fatalf("gagal ubah status ke in_progress: %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPatch, statusPath, adminToken, map[string]string{"status": "done"}); rec.Code != http.StatusOK {
		t.Fatalf("gagal ubah status ke done: %d (%s)", rec.Code, rec.Body.String())
	}

	if rec := doReq(http.MethodPost, responsesPath, wargaAToken, map[string]string{
		"message": "Balasan setelah done",
	}); rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for resident POST when status is done, got %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPost, responsesPath, adminToken, map[string]string{
		"message": "Balasan admin setelah done",
	}); rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for admin POST when status is done, got %d (%s)", rec.Code, rec.Body.String())
	}
}

func TestAdminStatsEndpoint(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	dbFile := filepath.Join(t.TempDir(), "test_admin_stats.db")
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

	registerAndLogin := func(name, house, username string, isAdmin bool) string {
		doReq(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
			"name":         name,
			"house_number": house,
			"username":     username,
			"password":     "password123",
		})
		if isAdmin {
			if _, err := db.Exec(`UPDATE users SET role = 'admin' WHERE username = ?`, username); err != nil {
				t.Fatalf("gagal set role admin: %v", err)
			}
		}
		res := doReq(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"username": username,
			"password": "password123",
		})
		var auth struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &auth); err != nil || auth.Data.Token == "" {
			t.Fatalf("gagal login %s: %s", username, res.Body.String())
		}
		return auth.Data.Token
	}

	wargaToken := registerAndLogin("Budi Santoso", "A-12", "budi.stats", false)
	adminToken := registerAndLogin("Pak RT", "A-00", "admin.stats", true)

	// 1. Tanpa token -> 401 Unauthorized
	if rec := doReq(http.MethodGet, "/api/v1/admin/stats", "", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 Unauthorized without token, got %d", rec.Code)
	}

	// 2. Warga biasa mengakses /admin/stats -> 403 Forbidden
	recWarga := doReq(http.MethodGet, "/api/v1/admin/stats", wargaToken, nil)
	if recWarga.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden for resident, got %d (%s)", recWarga.Code, recWarga.Body.String())
	}

	type statsResponse struct {
		Data struct {
			ByStatus struct {
				Pending    int `json:"pending"`
				InProgress int `json:"in_progress"`
				Done       int `json:"done"`
			} `json:"by_status"`
			ByCategory []struct {
				CategoryID   int64  `json:"category_id"`
				CategoryName string `json:"category_name"`
				Total        int    `json:"total"`
			} `json:"by_category"`
			Last7Days []struct {
				Date  string `json:"date"`
				Total int    `json:"total"`
			} `json:"last_7_days"`
		} `json:"data"`
	}

	// 3. Saat database belum memiliki aduan -> semua 0 dan last_7_days berisi 7 tanggal berurutan
	recEmpty := doReq(http.MethodGet, "/api/v1/admin/stats", adminToken, nil)
	if recEmpty.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on empty stats, got %d (%s)", recEmpty.Code, recEmpty.Body.String())
	}
	var emptyStats statsResponse
	if err := json.Unmarshal(recEmpty.Body.Bytes(), &emptyStats); err != nil {
		t.Fatalf("gagal parse empty stats: %v", err)
	}
	if emptyStats.Data.ByStatus.Pending != 0 || emptyStats.Data.ByStatus.InProgress != 0 || emptyStats.Data.ByStatus.Done != 0 {
		t.Fatalf("expected all zero by_status on empty DB, got %+v", emptyStats.Data.ByStatus)
	}
	if len(emptyStats.Data.ByCategory) != 3 {
		t.Fatalf("expected 3 categories on empty DB, got %d", len(emptyStats.Data.ByCategory))
	}
	if len(emptyStats.Data.Last7Days) != 7 {
		t.Fatalf("expected 7 days in last_7_days, got %d", len(emptyStats.Data.Last7Days))
	}

	// 4. Masukkan data aduan dengan berbagai status, kategori, dan waktu WIB
	wibLoc := time.FixedZone("WIB", 7*60*60)
	nowWIB := time.Now().In(wibLoc)
	todayWIB := time.Date(nowWIB.Year(), nowWIB.Month(), nowWIB.Day(), 0, 0, 0, 0, wibLoc)

	seedComplaints := []struct {
		categoryID int64
		status     string
		createdUTC string
	}{
		{
			categoryID: 1,
			status:     "pending",
			createdUTC: todayWIB.Add(1 * time.Hour).UTC().Format(time.RFC3339),
		},
		{
			categoryID: 1,
			status:     "in_progress",
			createdUTC: todayWIB.Add(6 * time.Hour).UTC().Format(time.RFC3339),
		},
		{
			categoryID: 2,
			status:     "done",
			createdUTC: todayWIB.AddDate(0, 0, -2).Add(14 * time.Hour).UTC().Format(time.RFC3339),
		},
		{
			categoryID: 1,
			status:     "pending",
			createdUTC: todayWIB.AddDate(0, 0, -8).Add(12 * time.Hour).UTC().Format(time.RFC3339),
		},
	}

	for i, sc := range seedComplaints {
		if _, err := db.Exec(`
			INSERT INTO complaints (user_id, category_id, title, body, status, created_at, updated_at)
			VALUES (1, ?, ?, 'Isi aduan uji statistik', ?, ?, ?)
		`, sc.categoryID, "Aduan Stats "+strconv.Itoa(i+1), sc.status, sc.createdUTC, sc.createdUTC); err != nil {
			t.Fatalf("gagal insert complaint stats ke-%d: %v", i+1, err)
		}
	}

	recStats := doReq(http.MethodGet, "/api/v1/admin/stats", adminToken, nil)
	if recStats.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on GET /admin/stats, got %d (%s)", recStats.Code, recStats.Body.String())
	}
	var got statsResponse
	if err := json.Unmarshal(recStats.Body.Bytes(), &got); err != nil {
		t.Fatalf("gagal parse stats response: %v", err)
	}

	if got.Data.ByStatus.Pending != 2 || got.Data.ByStatus.InProgress != 1 || got.Data.ByStatus.Done != 1 {
		t.Fatalf("by_status tidak sesuai: got %+v, want pending=2 in_progress=1 done=1", got.Data.ByStatus)
	}

	if len(got.Data.ByCategory) != 3 {
		t.Fatalf("expected 3 categories in by_category, got %d", len(got.Data.ByCategory))
	}
	if got.Data.ByCategory[0].CategoryID != 1 || got.Data.ByCategory[0].Total != 3 {
		t.Fatalf("kategori urutan 1 tidak sesuai: %+v", got.Data.ByCategory[0])
	}
	if got.Data.ByCategory[1].CategoryID != 2 || got.Data.ByCategory[1].Total != 1 {
		t.Fatalf("kategori urutan 2 tidak sesuai: %+v", got.Data.ByCategory[1])
	}
	if got.Data.ByCategory[2].CategoryID != 3 || got.Data.ByCategory[2].Total != 0 {
		t.Fatalf("kategori urutan 3 tidak sesuai: %+v", got.Data.ByCategory[2])
	}

	if len(got.Data.Last7Days) != 7 {
		t.Fatalf("expected 7 entries in last_7_days, got %d", len(got.Data.Last7Days))
	}
	expectedTodayStr := todayWIB.Format("2006-01-02")
	expectedTwoDaysAgoStr := todayWIB.AddDate(0, 0, -2).Format("2006-01-02")

	for i := 0; i < 7; i++ {
		expectedDate := todayWIB.AddDate(0, 0, -(6 - i)).Format("2006-01-02")
		entry := got.Data.Last7Days[i]
		if entry.Date != expectedDate {
			t.Fatalf("index %d: expected date %s, got %s", i, expectedDate, entry.Date)
		}
		switch expectedDate {
		case expectedTodayStr:
			if entry.Total != 2 {
				t.Fatalf("expected today (%s) total=2 (termasuk jam 01:00 & 06:00 WIB), got %d", expectedDate, entry.Total)
			}
		case expectedTwoDaysAgoStr:
			if entry.Total != 1 {
				t.Fatalf("expected 2 days ago (%s) total=1, got %d", expectedDate, entry.Total)
			}
		default:
			if entry.Total != 0 {
				t.Fatalf("expected date %s total=0, got %d", expectedDate, entry.Total)
			}
		}
	}
}

func TestComplaintAccessAndStatusGuard(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	dbFile := filepath.Join(t.TempDir(), "test_complaint_guards.db")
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

	if _, err := db.Exec(`
		INSERT INTO categories (name, is_active, created_at, updated_at)
		VALUES ('Infrastruktur & Jalan', 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
	`); err != nil {
		t.Fatalf("gagal seed kategori: %v", err)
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

	registerAndLogin := func(name, house, username string, isAdmin bool) string {
		doReq(http.MethodPost, "/api/v1/auth/register", "", map[string]string{
			"name":         name,
			"house_number": house,
			"username":     username,
			"password":     "password123",
		})
		if isAdmin {
			if _, err := db.Exec(`UPDATE users SET role = 'admin' WHERE username = ?`, username); err != nil {
				t.Fatalf("gagal set role admin: %v", err)
			}
		}
		res := doReq(http.MethodPost, "/api/v1/auth/login", "", map[string]string{
			"username": username,
			"password": "password123",
		})
		var auth struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &auth); err != nil || auth.Data.Token == "" {
			t.Fatalf("gagal login %s: %s", username, res.Body.String())
		}
		return auth.Data.Token
	}

	wargaAToken := registerAndLogin("Warga A", "A-01", "warga.guard.a", false)
	wargaBToken := registerAndLogin("Warga B", "B-02", "warga.guard.b", false)
	adminToken := registerAndLogin("Pak RT", "A-00", "admin.guard", true)

	// Warga B membuat 1 pengaduan (status awal: pending)
	recCreate := doReq(http.MethodPost, "/api/v1/complaints", wargaBToken, map[string]any{
		"category_id": 1,
		"title":       "Pipa air bocor di depan Blok B",
		"body":        "Air mengalir terus ke jalan sejak pagi.",
	})
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("gagal buat aduan Warga B: %d (%s)", recCreate.Code, recCreate.Body.String())
	}
	var created struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recCreate.Body.Bytes(), &created); err != nil || created.Data.ID == 0 {
		t.Fatalf("gagal parse ID aduan: %s", recCreate.Body.String())
	}

	complaintPath := "/api/v1/complaints/" + strconv.FormatInt(created.Data.ID, 10)
	statusPath := complaintPath + "/status"

	// 1. Warga A tidak bisa membaca maupun mengubah aduan milik Warga B -> wajib 404 Not Found
	recReadOther := doReq(http.MethodGet, complaintPath, wargaAToken, nil)
	if recReadOther.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found saat Warga A baca aduan Warga B, got %d (%s)", recReadOther.Code, recReadOther.Body.String())
	}
	if !strings.Contains(recReadOther.Body.String(), "Pengaduan tidak ditemukan") {
		t.Fatalf("pesan error 404 tidak sesuai kontrak: %s", recReadOther.Body.String())
	}

	recEditOther := doReq(http.MethodPatch, complaintPath, wargaAToken, map[string]string{
		"title": "Judul diubah warga lain",
	})
	if recEditOther.Code != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found saat Warga A ubah aduan Warga B, got %d (%s)", recEditOther.Code, recEditOther.Body.String())
	}
	if !strings.Contains(recEditOther.Body.String(), "Pengaduan tidak ditemukan") {
		t.Fatalf("pesan error 404 PATCH tidak sesuai kontrak: %s", recEditOther.Body.String())
	}

	// Pemilik asli (Warga B) tetap bisa membaca aduannya sendiri -> 200 OK
	if rec := doReq(http.MethodGet, complaintPath, wargaBToken, nil); rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK saat pemilik baca aduannya sendiri, got %d (%s)", rec.Code, rec.Body.String())
	}

	// 2. Warga tidak bisa mengubah status pengaduan -> wajib 403 Forbidden
	for _, token := range []string{wargaBToken, wargaAToken} {
		recStatusByResident := doReq(http.MethodPatch, statusPath, token, map[string]string{
			"status": "in_progress",
		})
		if recStatusByResident.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden saat warga ubah status, got %d (%s)", recStatusByResident.Code, recStatusByResident.Body.String())
		}
		if !strings.Contains(recStatusByResident.Body.String(), "Hanya admin yang dapat mengubah status pengaduan") {
			t.Fatalf("pesan error 403 tidak sesuai kontrak: %s", recStatusByResident.Body.String())
		}
	}

	// Admin juga tidak boleh mengubah isi pengaduan warga -> wajib 403 Forbidden
	recAdminEdit := doReq(http.MethodPatch, complaintPath, adminToken, map[string]string{
		"title": "Admin mencoba edit isi aduan",
	})
	if recAdminEdit.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden saat admin ubah isi aduan, got %d (%s)", recAdminEdit.Code, recAdminEdit.Body.String())
	}
	if !strings.Contains(recAdminEdit.Body.String(), "Admin tidak dapat mengubah isi pengaduan warga") {
		t.Fatalf("pesan error 403 admin edit tidak sesuai kontrak: %s", recAdminEdit.Body.String())
	}

	// 3. Warga B masih bisa mengubah aduannya saat status masih pending -> 200 OK
	recEditPending := doReq(http.MethodPatch, complaintPath, wargaBToken, map[string]string{
		"title": "Pipa air bocor di depan rumah B-02",
	})
	if recEditPending.Code != http.StatusOK {
		t.Fatalf("expected 200 OK saat pemilik ubah aduan berstatus pending, got %d (%s)", recEditPending.Code, recEditPending.Body.String())
	}

	// Admin mengubah status aduan menjadi in_progress -> 200 OK
	recInProgress := doReq(http.MethodPatch, statusPath, adminToken, map[string]string{
		"status": "in_progress",
	})
	if recInProgress.Code != http.StatusOK {
		t.Fatalf("gagal ubah status ke in_progress oleh admin: %d (%s)", recInProgress.Code, recInProgress.Body.String())
	}

	// Warga B tidak bisa mengubah aduan yang sudah in_progress -> wajib 409 Conflict
	recEditInProgress := doReq(http.MethodPatch, complaintPath, wargaBToken, map[string]string{
		"body": "Coba edit padahal sudah diproses",
	})
	if recEditInProgress.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict saat warga ubah aduan in_progress, got %d (%s)", recEditInProgress.Code, recEditInProgress.Body.String())
	}
	if !strings.Contains(recEditInProgress.Body.String(), "Pengaduan yang sudah diproses atau selesai tidak dapat diubah") {
		t.Fatalf("pesan error 409 tidak sesuai kontrak: %s", recEditInProgress.Body.String())
	}

	// Admin menyelesaikan aduan (done) -> Warga B tetap ditolak 409 Conflict jika mencoba edit
	if rec := doReq(http.MethodPatch, statusPath, adminToken, map[string]string{"status": "done"}); rec.Code != http.StatusOK {
		t.Fatalf("gagal ubah status ke done oleh admin: %d (%s)", rec.Code, rec.Body.String())
	}
	if rec := doReq(http.MethodPatch, complaintPath, wargaBToken, map[string]string{"title": "Edit setelah done"}); rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict saat warga ubah aduan done, got %d (%s)", rec.Code, rec.Body.String())
	}
}
