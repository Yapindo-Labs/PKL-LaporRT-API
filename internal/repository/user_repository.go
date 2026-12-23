package repository

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
)

var (
	ErrUserNotFound   = errors.New("pengguna tidak ditemukan")
	ErrUsernameExists = errors.New("username sudah digunakan")
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) CreateResident(name, houseNumber, username, passwordHash string) (*model.User, error) {
	now := time.Now().UTC().Format(time.RFC3339)

	res, err := r.db.Exec(`
		INSERT INTO users (name, house_number, username, password_hash, role, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'resident', ?, ?)
	`, name, houseNumber, username, passwordHash, now, now)
	if err != nil {
		if isUniqueConstraintError(err) {
			return nil, ErrUsernameExists
		}
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *UserRepository) GetByUsername(username string) (*model.User, error) {
	var u model.User
	var createdAt, updatedAt string

	err := r.db.QueryRow(`
		SELECT id, name, house_number, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = ?
	`, username).Scan(
		&u.ID, &u.Name, &u.HouseNumber, &u.Username, &u.PasswordHash, &u.Role, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	u.CreatedAt = normalizeISO8601(createdAt)
	u.UpdatedAt = normalizeISO8601(updatedAt)
	return &u, nil
}

func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	var u model.User
	var createdAt, updatedAt string

	err := r.db.QueryRow(`
		SELECT id, name, house_number, username, password_hash, role, created_at, updated_at
		FROM users
		WHERE id = ?
	`, id).Scan(
		&u.ID, &u.Name, &u.HouseNumber, &u.Username, &u.PasswordHash, &u.Role, &createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	u.CreatedAt = normalizeISO8601(createdAt)
	u.UpdatedAt = normalizeISO8601(updatedAt)
	return &u, nil
}

func (r *UserRepository) UpdatePassword(id int64, newPasswordHash string) error {
	now := time.Now().UTC().Format(time.RFC3339)

	res, err := r.db.Exec(`
		UPDATE users
		SET password_hash = ?, updated_at = ?
		WHERE id = ?
	`, newPasswordHash, now, id)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "constraint failed")
}

func normalizeISO8601(raw string) string {
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC().Format(time.RFC3339)
		}
	}
	return raw
}