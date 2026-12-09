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
	ErrInvalidStatusTransition    = errors.New("transisi status tidak sesuai urutan atau pengaduan sudah selesai")
	ErrComplaintAlreadyDone       = errors.New("pengaduan yang sudah selesai tidak dapat diberi tanggapan")
)

type ComplaintRepository struct {
	db *sql.DB
}

func NewComplaintRepository(db *sql.DB) *ComplaintRepository {
	return &ComplaintRepository{db: db}
}

func (r *ComplaintRepository) List(filter model.ComplaintListFilter) ([]model.Complaint, int, error) {
	conditions := []string{}
	args := []any{}

	if filter.UserID != nil {
		conditions = append(conditions, `c.user_id = ?`)
		args = append(args, *filter.UserID)
	}
	if filter.Status != "" {
		conditions = append(conditions, `c.status = ?`)
		args = append(args, filter.Status)
	}
	if filter.CategoryID != nil {
		conditions = append(conditions, `c.category_id = ?`)
		args = append(args, *filter.CategoryID)
	}
	if filter.Query != "" {
		conditions = append(conditions, `LOWER(c.title) LIKE ? ESCAPE '\'`)
		args = append(args, "%"+escapeLike(strings.ToLower(filter.Query))+"%")
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + strings.Join(conditions, " AND ")
	}

	countQuery := `
		SELECT COUNT(1)
		FROM complaints c
		JOIN categories cat ON cat.id = c.category_id
		JOIN users u ON u.id = c.user_id
	` + whereClause

	var total int
	if err := r.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	offset := (filter.Page - 1) * filter.PerPage
	listQuery := `
		SELECT
			c.id, c.user_id, c.category_id, c.title, c.body, c.status,
			cat.id, cat.name,
			u.id, u.name, u.house_number,
			c.created_at, c.updated_at
		FROM complaints c
		JOIN categories cat ON cat.id = c.category_id
		JOIN users u ON u.id = c.user_id
	` + whereClause + `
		ORDER BY c.created_at DESC, c.id DESC
		LIMIT ? OFFSET ?
	`

	listArgs := append(append([]any{}, args...), filter.PerPage, offset)
	rows, err := r.db.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	complaints := []model.Complaint{}
	for rows.Next() {
		var c model.Complaint
		var createdAt, updatedAt string

		if err := rows.Scan(
			&c.ID, &c.UserID, &c.CategoryID, &c.Title, &c.Body, &c.Status,
			&c.Category.ID, &c.Category.Name,
			&c.User.ID, &c.User.Name, &c.User.HouseNumber,
			&createdAt, &updatedAt,
		); err != nil {
			return nil, 0, err
		}

		c.CreatedAt = normalizeISO8601Complaint(createdAt)
		c.UpdatedAt = normalizeISO8601Complaint(updatedAt)
		complaints = append(complaints, c)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	return complaints, total, nil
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

func (r *ComplaintRepository) UpdateStatus(id, adminID int64, nextStatus string, validateFn func(current, next string) error) (*model.Complaint, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var currentStatus string
	err = tx.QueryRow(`SELECT status FROM complaints WHERE id = ?`, id).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrComplaintNotFound
		}
		return nil, err
	}

	if err := validateFn(currentStatus, nextStatus); err != nil {
		return nil, ErrInvalidStatusTransition
	}

	now := time.Now().UTC().Format(time.RFC3339)

	res, err := tx.Exec(`
		UPDATE complaints
		SET status = ?, updated_at = ?
		WHERE id = ?
	`, nextStatus, now, id)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, ErrComplaintNotFound
	}

	_, err = tx.Exec(`
		INSERT INTO complaint_status_histories (complaint_id, from_status, to_status, changed_by, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, id, currentStatus, nextStatus, adminID, now)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return r.GetByID(id)
}

func (r *ComplaintRepository) ListResponses(complaintID int64) ([]model.ComplaintResponse, error) {
	rows, err := r.db.Query(`
		SELECT
			r.id, r.complaint_id, r.user_id, r.message,
			u.id, u.name, u.role,
			r.created_at
		FROM complaint_responses r
		JOIN users u ON u.id = r.user_id
		WHERE r.complaint_id = ?
		ORDER BY r.created_at ASC, r.id ASC
	`, complaintID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	responses := []model.ComplaintResponse{}
	for rows.Next() {
		var item model.ComplaintResponse
		var createdAt string

		if err := rows.Scan(
			&item.ID, &item.ComplaintID, &item.UserID, &item.Message,
			&item.User.ID, &item.User.Name, &item.User.Role,
			&createdAt,
		); err != nil {
			return nil, err
		}

		item.CreatedAt = normalizeISO8601Complaint(createdAt)
		responses = append(responses, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return responses, nil
}

func (r *ComplaintRepository) CreateResponse(complaintID, userID int64, message string) (*model.ComplaintResponse, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var currentStatus string
	err = tx.QueryRow(`SELECT status FROM complaints WHERE id = ?`, complaintID).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrComplaintNotFound
		}
		return nil, err
	}

	if currentStatus == "done" {
		return nil, ErrComplaintAlreadyDone
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.Exec(`
		INSERT INTO complaint_responses (complaint_id, user_id, message, created_at)
		VALUES (?, ?, ?, ?)
	`, complaintID, userID, message, now)
	if err != nil {
		return nil, err
	}

	responseID, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	var created model.ComplaintResponse
	var createdAt string
	err = tx.QueryRow(`
		SELECT
			r.id, r.complaint_id, r.user_id, r.message,
			u.id, u.name, u.role,
			r.created_at
		FROM complaint_responses r
		JOIN users u ON u.id = r.user_id
		WHERE r.id = ?
	`, responseID).Scan(
		&created.ID, &created.ComplaintID, &created.UserID, &created.Message,
		&created.User.ID, &created.User.Name, &created.User.Role,
		&createdAt,
	)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	created.CreatedAt = normalizeISO8601Complaint(createdAt)
	return &created, nil
}

func escapeLike(s string) string {
	r := strings.NewReplacer(
		`\`, `\\`,
		`%`, `\%`,
		`_`, `\_`,
	)
	return r.Replace(s)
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
