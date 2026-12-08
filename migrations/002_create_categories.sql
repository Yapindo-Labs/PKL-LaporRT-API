CREATE TABLE IF NOT EXISTS categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE COLLATE NOCASE,
    is_active BOOLEAN NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- Seed kategori awal jika tabel masih kosong
INSERT OR IGNORE INTO categories (name, is_active, created_at, updated_at) VALUES 
('Infrastruktur & Jalan', 1, '2026-12-02T07:00:00Z', '2026-12-02T07:00:00Z'),
('Kebersihan & Sampah', 1, '2026-12-02T07:05:00Z', '2026-12-02T07:05:00Z'),
('Keamanan & Ronda', 1, '2026-12-02T07:10:00Z', '2026-12-02T07:10:00Z');