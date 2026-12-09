package service

import (
	"database/sql"
	"errors"
	"net/http"
	"testing"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
	_ "modernc.org/sqlite"
)

func TestValidateStatusTransition(t *testing.T) {
	tests := []struct {
		name      string
		current   string
		next      string
		wantError error
	}{
		// Transisi valid
		{
			name:      "pending ke in_progress berhasil",
			current:   "pending",
			next:      "in_progress",
			wantError: nil,
		},
		{
			name:      "in_progress ke done berhasil",
			current:   "in_progress",
			next:      "done",
			wantError: nil,
		},

		// Transisi melanggar aturan urutan -> 409
		{
			name:      "lompat dari pending langsung ke done ditolak",
			current:   "pending",
			next:      "done",
			wantError: ErrInvalidStatusTransition,
		},
		{
			name:      "mundur dari in_progress ke pending ditolak",
			current:   "in_progress",
			next:      "pending",
			wantError: ErrInvalidStatusTransition,
		},
		{
			name:      "mundur dari done ke in_progress ditolak",
			current:   "done",
			next:      "in_progress",
			wantError: ErrInvalidStatusTransition,
		},
		{
			name:      "mundur dari done ke pending ditolak",
			current:   "done",
			next:      "pending",
			wantError: ErrInvalidStatusTransition,
		},
		{
			name:      "status sama pending ke pending ditolak",
			current:   "pending",
			next:      "pending",
			wantError: ErrInvalidStatusTransition,
		},
		{
			name:      "status sama in_progress ke in_progress ditolak",
			current:   "in_progress",
			next:      "in_progress",
			wantError: ErrInvalidStatusTransition,
		},
		{
			name:      "status sama done ke done ditolak",
			current:   "done",
			next:      "done",
			wantError: ErrInvalidStatusTransition,
		},

		// Nilai status tidak valid -> 400
		{
			name:      "status tujuan kosong ditolak",
			current:   "pending",
			next:      "",
			wantError: ErrInvalidStatusValue,
		},
		{
			name:      "status tujuan tidak dikenal ditolak",
			current:   "pending",
			next:      "cancelled",
			wantError: ErrInvalidStatusValue,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateStatusTransition(tc.current, tc.next)
			if !errors.Is(err, tc.wantError) {
				t.Fatalf("ValidateStatusTransition(%q, %q) = %v; ingin %v", tc.current, tc.next, err, tc.wantError)
			}
		})
	}
}

func setupComplaintTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("gagal membuka sqlite memory: %v", err)
	}

	schema := `
	CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		house_number TEXT NOT NULL,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE categories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		is_active BOOLEAN NOT NULL DEFAULT 1,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE complaints (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		category_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		body TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE complaint_status_histories (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		complaint_id INTEGER NOT NULL,
		from_status TEXT,
		to_status TEXT NOT NULL,
		changed_by INTEGER NOT NULL,
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	INSERT INTO users (id, name, house_number, username, password_hash, role)
	VALUES
		(1, 'Pak RT', 'RT-01', 'admin.rt', 'hash', 'admin'),
		(2, 'Budi Santoso', 'A-12', 'budi.santoso', 'hash', 'resident');

	INSERT INTO categories (id, name, is_active)
	VALUES (1, 'Infrastruktur & Jalan', 1);
	`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("gagal menjalankan schema test: %v", err)
	}

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

func TestUpdateComplaintStatus_TransactionAndGetDetail(t *testing.T) {
	db := setupComplaintTestDB(t)
	repo := repository.NewComplaintRepository(db)
	svc := NewComplaintService(repo)

	// Buat aduan awal (status otomatis 'pending' + 1 riwayat awal)
	created, err := repo.Create(2, 1, "Lampu jalan mati", "Lampu depan blok A mati")
	if err != nil {
		t.Fatalf("gagal membuat aduan awal: %v", err)
	}

	// 1. Coba lompat dari pending langsung ke done -> wajib ditolak 409
	_, err = svc.UpdateComplaintStatus(created.ID, 1, "done")
	var appErr *AppError
	if !errors.As(err, &appErr) || appErr.Status != http.StatusConflict {
		t.Fatalf("ingin error 409 Conflict saat lompat status, dapat: %v", err)
	}

	// 2. Ubah pending -> in_progress -> wajib sukses 200 & nambah riwayat
	updated1, err := svc.UpdateComplaintStatus(created.ID, 1, "in_progress")
	if err != nil {
		t.Fatalf("gagal ubah status ke in_progress: %v", err)
	}
	if updated1.Status != "in_progress" {
		t.Fatalf("status = %q; ingin 'in_progress'", updated1.Status)
	}

	// 3. Ubah in_progress -> done -> wajib sukses 200
	updated2, err := svc.UpdateComplaintStatus(created.ID, 1, "done")
	if err != nil {
		t.Fatalf("gagal ubah status ke done: %v", err)
	}
	if updated2.Status != "done" {
		t.Fatalf("status = %q; ingin 'done'", updated2.Status)
	}

	// 4. Ubah done -> in_progress -> wajib ditolak 409
	_, err = svc.UpdateComplaintStatus(created.ID, 1, "in_progress")
	if !errors.As(err, &appErr) || appErr.Status != http.StatusConflict {
		t.Fatalf("ingin error 409 Conflict saat aduan sudah done, dapat: %v", err)
	}

	// 5. Pastikan GET detail mengembalikan 3 riwayat berurutan
	detail, err := svc.GetComplaintDetail(created.ID, 2, "resident")
	if err != nil {
		t.Fatalf("gagal ambil detail pengaduan: %v", err)
	}
	if len(detail.StatusHistories) != 3 {
		t.Fatalf("jumlah status_histories = %d; ingin 3", len(detail.StatusHistories))
	}
	if detail.StatusHistories[1].FromStatus == nil || *detail.StatusHistories[1].FromStatus != "pending" || detail.StatusHistories[1].ToStatus != "in_progress" {
		t.Fatalf("riwayat ke-2 tidak sesuai: %+v", detail.StatusHistories[1])
	}
	if detail.StatusHistories[2].FromStatus == nil || *detail.StatusHistories[2].FromStatus != "in_progress" || detail.StatusHistories[2].ToStatus != "done" {
		t.Fatalf("riwayat ke-3 tidak sesuai: %+v", detail.StatusHistories[2])
	}
}
