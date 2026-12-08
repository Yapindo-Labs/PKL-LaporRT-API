package repository

import (
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
)

var (
	ErrComplaintNotFound          = errors.New("pengaduan tidak ditemukan")
	ErrCategoryInactiveOrNotFound = errors.New("kategori tidak ditemukan atau tidak aktif")
)

type ComplaintRepository struct {
	db *sql.DB
}

func NewComplaintRepository(db *sql.DB) *ComplaintRepository {
	return &ComplaintRepository{db: db}
}

func (r *ComplaintRepository) Create(userID, categoryID int64, title, body string) (*model.Complaint, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var isActive bool
	err = tx.QueryRow(`SELECT is_active FROM categories WHERE id = ?`, categoryID).Scan(&isActive)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrCategoryInactiveOrNotFound
		}
		return nil, err
	}
	if !isActive {
		return nil, ErrCategoryInactiveOrNotFound
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(`
		INSERT INTO complaints (user_id, category_id, title, body, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, 'pending', ?, ?)
	`, userID, categoryID, title, body, now, now)
	if err != nil {
		return nil, err
	}

	complaintID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(`
		INSERT INTO complaint_status_histories (complaint_id, from_status, to_status, changed_by, created_at)
		VALUES (?, NULL, 'pending', ?, ?)
	`, complaintID, userID, now)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetByID(complaintID)
}

func (r *ComplaintRepository) GetByID(id int64) (*model.Complaint, error) {
	var c model.Complaint
	var createdAt, updatedAt string

	err := r.db.QueryRow(`
		SELECT
			c.id, c.user_id, c.category_id, c.title, c.body, c.status,
			cat.id, cat.name,
			u.id, u.name, u.house_number,
			c.created_at, c.updated_at
		FROM complaints c
		JOIN categories cat ON cat.id = c.category_id
		JOIN users u ON u.id = c.user_id
		WHERE c.id = ?
	`, id).Scan(
		&c.ID, &c.UserID, &c.CategoryID, &c.Title, &c.Body, &c.Status,
		&c.Category.ID, &c.Category.Name,
		&c.User.ID, &c.User.Name, &c.User.HouseNumber,
		&createdAt, &updatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrComplaintNotFound
		}
		return nil, err
	}

	c.CreatedAt = normalizeISO8601Complaint(createdAt)
	c.UpdatedAt = normalizeISO8601Complaint(updatedAt)
	return &c, nil
}

func (r *ComplaintRepository) GetDetailByID(id int64) (*model.ComplaintDetail, error) {
	complaint, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(`
		SELECT
			h.id, h.complaint_id, h.from_status, h.to_status,
			u.id, u.name, u.role,
			h.created_at
		FROM complaint_status_histories h
		JOIN users u ON u.id = h.changed_by
		WHERE h.complaint_id = ?
		ORDER BY h.created_at ASC, h.id ASC
	`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	histories := []model.ComplaintStatusHistory{}
	for rows.Next() {
		var h model.ComplaintStatusHistory
		var fromStatus sql.NullString
		var createdAt string

		if err := rows.Scan(
			&h.ID, &h.ComplaintID, &fromStatus, &h.ToStatus,
			&h.ChangedBy.ID, &h.ChangedBy.Name, &h.ChangedBy.Role,
			&createdAt,
		); err != nil {
			return nil, err
		}

		if fromStatus.Valid {
			val := fromStatus.String
			h.FromStatus = &val
		}
		h.CreatedAt = normalizeISO8601Complaint(createdAt)
		histories = append(histories, h)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &model.ComplaintDetail{
		Complaint:       *complaint,
		StatusHistories: histories,
	}, nil
}

func (r *ComplaintRepository) Update(id int64, categoryID *int64, title, body *string) (*model.Complaint, error) {
	current, err := r.GetByID(id)
	if err != nil {
		return nil, err
	}

	newCategoryID := current.CategoryID
	if categoryID != nil {
		var isActive bool
		err := r.db.QueryRow(`SELECT is_active FROM categories WHERE id = ?`, *categoryID).Scan(&isActive)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, ErrCategoryInactiveOrNotFound
			}
			return nil, err
		}
		if !isActive {
			return nil, ErrCategoryInactiveOrNotFound
		}
		newCategoryID = *categoryID
	}

	newTitle := current.Title
	if title != nil {
		newTitle = strings.TrimSpace(*title)
	}

	newBody := current.Body
	if body != nil {
		newBody = strings.TrimSpace(*body)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	_, err = r.db.Exec(`
		UPDATE complaints
		SET category_id = ?, title = ?, body = ?, updated_at = ?
		WHERE id = ?
	`, newCategoryID, newTitle, newBody, now, id)
	if err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func normalizeISO8601Complaint(raw string) string {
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