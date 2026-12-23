package service

import (
	"errors"
	"strings"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
)

var (
	ErrInvalidStatusValue      = errors.New("nilai status tidak valid")
	ErrInvalidStatusTransition = errors.New("transisi status tidak sesuai urutan atau pengaduan sudah selesai")
)

type ComplaintService struct {
	complaintRepo *repository.ComplaintRepository
}

func NewComplaintService(complaintRepo *repository.ComplaintRepository) *ComplaintService {
	return &ComplaintService{complaintRepo: complaintRepo}
}

func ValidateStatusTransition(currentStatus, nextStatus string) error {
	switch nextStatus {
	case "pending", "in_progress", "done":
	default:
		return ErrInvalidStatusValue
	}

	if currentStatus == "pending" && nextStatus == "in_progress" {
		return nil
	}
	if currentStatus == "in_progress" && nextStatus == "done" {
		return nil
	}

	return ErrInvalidStatusTransition
}

func (s *ComplaintService) ListComplaints(requesterID int64, role string, filter model.ComplaintListFilter) ([]model.Complaint, response.Meta, error) {
	if filter.Page == 0 {
		filter.Page = 1
	}
	if filter.PerPage == 0 {
		filter.PerPage = 10
	}

	if filter.Page < 1 || filter.PerPage < 1 || filter.PerPage > 50 {
		return nil, response.Meta{}, &AppError{Status: 400, Message: "Parameter query tidak valid (per_page maksimal 50)"}
	}

	filter.Status = strings.TrimSpace(filter.Status)
	if filter.Status != "" && filter.Status != "pending" && filter.Status != "in_progress" && filter.Status != "done" {
		return nil, response.Meta{}, &AppError{Status: 400, Message: "Parameter query tidak valid (per_page maksimal 50)"}
	}

	if filter.CategoryID != nil && *filter.CategoryID <= 0 {
		return nil, response.Meta{}, &AppError{Status: 400, Message: "Parameter query tidak valid (per_page maksimal 50)"}
	}

	filter.Query = strings.TrimSpace(filter.Query)

	if role != "admin" {
		uid := requesterID
		filter.UserID = &uid
	} else {
		filter.UserID = nil
	}

	items, total, err := s.complaintRepo.List(filter)
	if err != nil {
		return nil, response.Meta{}, err
	}

	meta := response.Meta{
		Page:    filter.Page,
		PerPage: filter.PerPage,
		Total:   total,
	}
	return items, meta, nil
}

func (s *ComplaintService) CreateComplaint(userID int64, req model.CreateComplaintRequest) (*model.Complaint, error) {
	title := strings.TrimSpace(req.Title)
	body := strings.TrimSpace(req.Body)

	if req.CategoryID <= 0 || title == "" || body == "" {
		return nil, &AppError{Status: 400, Message: "Input tidak valid atau kategori tidak aktif"}
	}

	complaint, err := s.complaintRepo.Create(userID, req.CategoryID, title, body)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryInactiveOrNotFound) {
			return nil, &AppError{Status: 400, Message: "Input tidak valid atau kategori tidak aktif"}
		}
		return nil, err
	}

	return complaint, nil
}

func (s *ComplaintService) GetComplaintDetail(id, requesterID int64, role string) (*model.ComplaintDetail, error) {
	if id <= 0 {
		return nil, &AppError{Status: 400, Message: "ID pengaduan tidak valid"}
	}

	detail, err := s.complaintRepo.GetDetailByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		return nil, err
	}

	if role != "admin" && detail.UserID != requesterID {
		return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
	}

	return detail, nil
}

func (s *ComplaintService) UpdateComplaint(id, requesterID int64, req model.UpdateComplaintRequest) (*model.Complaint, error) {
	if id <= 0 {
		return nil, &AppError{Status: 400, Message: "ID pengaduan tidak valid"}
	}

	if req.CategoryID == nil && req.Title == nil && req.Body == nil {
		return nil, &AppError{Status: 400, Message: "Data pembaruan tidak valid atau kategori tidak aktif"}
	}
	if req.CategoryID != nil && *req.CategoryID <= 0 {
		return nil, &AppError{Status: 400, Message: "Data pembaruan tidak valid atau kategori tidak aktif"}
	}
	if req.Title != nil && strings.TrimSpace(*req.Title) == "" {
		return nil, &AppError{Status: 400, Message: "Data pembaruan tidak valid atau kategori tidak aktif"}
	}
	if req.Body != nil && strings.TrimSpace(*req.Body) == "" {
		return nil, &AppError{Status: 400, Message: "Data pembaruan tidak valid atau kategori tidak aktif"}
	}

	existing, err := s.complaintRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		return nil, err
	}

	if existing.UserID != requesterID {
		return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
	}

	if existing.Status != "pending" {
		return nil, &AppError{Status: 409, Message: "Pengaduan yang sudah diproses atau selesai tidak dapat diubah"}
	}

	updated, err := s.complaintRepo.Update(id, req.CategoryID, req.Title, req.Body)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		if errors.Is(err, repository.ErrCategoryInactiveOrNotFound) {
			return nil, &AppError{Status: 400, Message: "Data pembaruan tidak valid atau kategori tidak aktif"}
		}
		return nil, err
	}

	return updated, nil
}

func (s *ComplaintService) UpdateComplaintStatus(id, adminID int64, rawStatus string) (*model.Complaint, error) {
	if id <= 0 {
		return nil, &AppError{Status: 400, Message: "ID pengaduan tidak valid"}
	}

	nextStatus := strings.TrimSpace(rawStatus)
	switch nextStatus {
	case "pending", "in_progress", "done":
	default:
		return nil, &AppError{Status: 400, Message: "Nilai status tidak valid"}
	}

	updated, err := s.complaintRepo.UpdateStatus(id, adminID, nextStatus, ValidateStatusTransition)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		if errors.Is(err, repository.ErrInvalidStatusTransition) {
			return nil, &AppError{Status: 409, Message: "Transisi status tidak sesuai urutan atau pengaduan sudah selesai"}
		}
		return nil, err
	}

	return updated, nil
}

func (s *ComplaintService) ListComplaintResponses(complaintID, requesterID int64, role string) ([]model.ComplaintResponse, error) {
	if complaintID <= 0 {
		return nil, &AppError{Status: 400, Message: "ID pengaduan tidak valid"}
	}

	complaint, err := s.complaintRepo.GetByID(complaintID)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		return nil, err
	}

	if role != "admin" && complaint.UserID != requesterID {
		return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
	}

	return s.complaintRepo.ListResponses(complaintID)
}

func (s *ComplaintService) CreateComplaintResponse(complaintID, requesterID int64, role string, req model.CreateComplaintResponseRequest) (*model.ComplaintResponse, error) {
	if complaintID <= 0 {
		return nil, &AppError{Status: 400, Message: "ID pengaduan tidak valid"}
	}

	message := strings.TrimSpace(req.Message)
	if message == "" {
		return nil, &AppError{Status: 400, Message: "Isi tanggapan wajib diisi"}
	}

	complaint, err := s.complaintRepo.GetByID(complaintID)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		return nil, err
	}

	if role != "admin" && complaint.UserID != requesterID {
		return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
	}

	if complaint.Status == "done" {
		return nil, &AppError{Status: 409, Message: "Pengaduan yang sudah selesai tidak dapat diberi tanggapan"}
	}

	created, err := s.complaintRepo.CreateResponse(complaintID, requesterID, message)
	if err != nil {
		if errors.Is(err, repository.ErrComplaintNotFound) {
			return nil, &AppError{Status: 404, Message: "Pengaduan tidak ditemukan"}
		}
		if errors.Is(err, repository.ErrComplaintAlreadyDone) {
			return nil, &AppError{Status: 409, Message: "Pengaduan yang sudah selesai tidak dapat diberi tanggapan"}
		}
		return nil, err
	}

	return created, nil
}
