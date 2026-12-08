package service

import (
	"errors"
	"strings"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
)

type CategoryService struct {
	categoryRepo *repository.CategoryRepository
}

func NewCategoryService(categoryRepo *repository.CategoryRepository) *CategoryService {
	return &CategoryService{categoryRepo: categoryRepo}
}

func (s *CategoryService) GetAllCategories(role string) ([]model.Category, error) {
	isAdmin := role == "admin"
	list, err := s.categoryRepo.GetAll(isAdmin)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []model.Category{}
	}
	return list, nil
}

func (s *CategoryService) CreateCategory(req model.CreateCategoryRequest) (*model.Category, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, &AppError{Status: 400, Message: "Nama kategori wajib diisi"}
	}

	category, err := s.categoryRepo.Create(name)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNameExists) {
			return nil, &AppError{Status: 409, Message: "Nama kategori sudah digunakan"}
		}
		return nil, err
	}

	return category, nil
}

func (s *CategoryService) UpdateCategory(id int64, req model.UpdateCategoryRequest) (*model.Category, error) {
	if id <= 0 {
		return nil, &AppError{Status: 400, Message: "ID atau data pembaruan kategori tidak valid"}
	}
	if req.Name == nil && req.IsActive == nil {
		return nil, &AppError{Status: 400, Message: "ID atau data pembaruan kategori tidak valid"}
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		return nil, &AppError{Status: 400, Message: "ID atau data pembaruan kategori tidak valid"}
	}

	category, err := s.categoryRepo.Update(id, req.Name, req.IsActive)
	if err != nil {
		if errors.Is(err, repository.ErrCategoryNotFound) {
			return nil, &AppError{Status: 404, Message: "Kategori tidak ditemukan"}
		}
		if errors.Is(err, repository.ErrCategoryNameExists) {
			return nil, &AppError{Status: 409, Message: "Nama kategori sudah digunakan"}
		}
		return nil, err
	}

	return category, nil
}