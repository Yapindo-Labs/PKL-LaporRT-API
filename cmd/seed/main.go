package main

import (
	"errors"
	"flag"
	"log"
	"os"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/config"
	"golang.org/x/crypto/bcrypt"
)

const defaultAdminPasswordPlaceholder = "ganti_dengan_password_admin_minimal_8_karakter"

func main() {
	reset := flag.Bool("reset", false, "Hapus file database lama lalu buat ulang dari awal")
	flag.Parse()

	cfg := config.Load()

	if cfg.AdminPassword == "" {
		log.Fatal("ADMIN_PASSWORD wajib diisi di file .env sebelum menjalankan seed")
	}
	if cfg.AdminPassword == defaultAdminPasswordPlaceholder {
		log.Fatal("ADMIN_PASSWORD tidak boleh menggunakan nilai contoh dari .env.example")
	}
	if len([]rune(cfg.AdminPassword)) < 8 {
		log.Fatal("ADMIN_PASSWORD minimal harus 8 karakter")
	}

	if *reset {
		for _, suffix := range []string{"", "-wal", "-shm"} {
			if err := os.Remove(cfg.DBPath + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
				log.Fatalf("Gagal menghapus file database lama (%s): %v", cfg.DBPath+suffix, err)
			}
		}
		log.Printf("Database lama berhasil dihapus: %s", cfg.DBPath)
	}

	db, err := config.NewSQLite(cfg)
	if err != nil {
		log.Fatalf("Gagal membuka koneksi SQLite: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	if err := config.RunMigrations(db, "migrations"); err != nil {
		log.Fatalf("Gagal menjalankan migrasi SQL: %v", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Gagal melakukan hash password admin: %v", err)
	}

	query := `
		INSERT INTO users (name, house_number, username, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'admin', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
		ON CONFLICT(username) DO UPDATE SET
			name = excluded.name,
			house_number = excluded.house_number,
			password_hash = excluded.password_hash,
			role = 'admin',
			updated_at = CURRENT_TIMESTAMP;
	`

	if _, err := db.Exec(query, cfg.AdminName, cfg.AdminHouseNumber, cfg.AdminUsername, string(hashedPassword)); err != nil {
		log.Fatalf("Gagal menyimpan akun admin: %v", err)
	}

	initialCategories := []string{
		"Infrastruktur & Jalan",
		"Kebersihan & Sampah",
		"Keamanan & Ronda",
	}

	for _, name := range initialCategories {
		_, err := db.Exec(`
			INSERT INTO categories (name, is_active, created_at, updated_at)
			SELECT ?, 1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP
			WHERE NOT EXISTS (
				SELECT 1 FROM categories WHERE LOWER(name) = LOWER(?)
			)
		`, name, name)
		if err != nil {
			log.Fatalf("Gagal menyimpan kategori awal '%s': %v", name, err)
		}
	}

	log.Printf("Migrasi selesai, akun admin '%s' dan kategori awal siap digunakan pada %s", cfg.AdminUsername, cfg.DBPath)
}