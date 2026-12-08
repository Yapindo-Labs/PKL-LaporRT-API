package repository

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
)

var (
	ErrCategoryNotFound   = errors.New("kategori tidak ditemukan")
	ErrCategoryNameExists = errors.New("nama kategori sudah digunakan")
)

type CategoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) GetAll(isAdmin bool) ([]model.Category, error) {
	query := `SELECT id, name, is_active, created_at, updated_at FROM categories`
	if !isAdmin {
		query += ` WHERE is_active = 1`
	}
	query += ` ORDER BY id ASC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []model.Category{}
	for rows.Next() {
		var c model.Category
		var createdAt, updatedAt string
		if err := rows.Scan(&c.ID, &c.Name, &c.IsActive, &createdAt, &updatedAt); err != nil {
			return nil, err
		}
		c.CreatedAt = normalizeISO8601Category(createdAt)
		c.UpdatedAt = normalizeISO8601Category(updatedAt)
		categories = append(categories, c)
	}

	return categories, nil
}

func (r *CategoryRepository) Create(name string) (*model.Category, error) {
	var count int
	if err := r.db.QueryRow(`SELECT COUNT(1) FROM categories WHERE LOWER(name) = LOWER(?)`, name).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrCategoryNameExists
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.Exec(`
		INSERT INTO categories (name, is_active, created_at, updated_at)
		VALUES (?, 1, ?, ?)
	`, name, now, now)
	if err != nil {
		if isUniqueConstraintErrorCategory(err) {
			return nil, ErrCategoryNameExists
		}
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *CategoryRepository) GetByID(id int64) (*model.Category, error) {
	var c model.Category
	var createdAt, updatedAt string
	err := r.db.QueryRow(`
		SELECT id, name, is_active, created_at, updated_at
		FROM categories WHERE id = ?
	`, id).Scan(&c.ID, &c.Name, &c.IsActive, &createdAt, &updatedAt)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	c.CreatedAt = normalizeISO8601Category(createdAt)
	c.UpdatedAt = normalizeISO8601Category(updatedAt)
	return &c, nil
}

func (r *CategoryRepository) Update(id int64, name *string, isActive *bool) (*model.Category, error) {
	current, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	newName := current.Name
	if name != nil {
		newName = strings.TrimSpace(*name)
		var count int
		if err := r.db.QueryRow(`SELECT COUNT(1) FROM categories WHERE LOWER(name) = LOWER(?) AND id != ?`, newName, id).Scan(&count); err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, ErrCategoryNameExists
		}
	}

	newIsActive := current.IsActive
	if isActive != nil {
		newIsActive = *isActive
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err = r.db.Exec(`
		UPDATE categories
		SET name = ?, is_active = ?, updated_at = ?
		WHERE id = ?
	`, newName, newIsActive, now, id)

	if err != nil {
		if isUniqueConstraintErrorCategory(err) {
			return nil, ErrCategoryNameExists
		}
		return nil, err
	}

	return r.GetByID(id)
}

func isUniqueConstraintErrorCategory(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") || strings.Contains(msg, "constraint failed")
}

func normalizeISO8601Category(raw string) string {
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