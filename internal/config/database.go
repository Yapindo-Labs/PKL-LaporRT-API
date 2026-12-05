package config

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

func NewSQLite(cfg *Config) (*sql.DB, error) {
	if dir := filepath.Dir(cfg.DBPath); dir != "." && dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, err
		}
	}

	dsn := cfg.DBPath
	if !strings.Contains(dsn, "foreign_keys") {
		if strings.Contains(dsn, "?") {
			dsn += "&_pragma=foreign_keys(1)"
		} else {
			dsn += "?_pragma=foreign_keys(1)"
		}
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}

func RunMigrations(db *sql.DB, migrationsDir string) error {
	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("gagal membaca direktori migrasi %s: %w", migrationsDir, err)
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}

		sqlPath := filepath.Join(migrationsDir, entry.Name())
		content, err := os.ReadFile(sqlPath)
		if err != nil {
			return fmt.Errorf("gagal membaca berkas migrasi %s: %w", entry.Name(), err)
		}

		if _, err := tx.Exec(string(content)); err != nil {
			return fmt.Errorf("gagal mengeksekusi migrasi %s: %w", entry.Name(), err)
		}
	}

	return tx.Commit()
}