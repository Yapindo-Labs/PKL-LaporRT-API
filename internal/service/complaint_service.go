package service

import (
	"errors"
	"strings"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
)

type ComplaintService struct {
	complaintRepo *repository.ComplaintRepository
}

func NewComplaintService(complaintRepo *repository.ComplaintRepository) *ComplaintService {
	return &ComplaintService{complaintRepo: complaintRepo}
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