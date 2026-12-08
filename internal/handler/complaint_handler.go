package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/middleware"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/service"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
	"github.com/go-chi/chi/v5"
)

type ComplaintHandler struct {
	complaintService *service.ComplaintService
}

func NewComplaintHandler(complaintService *service.ComplaintService) *ComplaintHandler {
	return &ComplaintHandler{complaintService: complaintService}
}

func (h *ComplaintHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateComplaintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Input tidak valid atau kategori tidak aktif")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}

	complaint, err := h.complaintService.CreateComplaint(userID, req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, complaint)
}

func (h *ComplaintHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "ID pengaduan tidak valid")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}
	role := middleware.GetUserRole(r.Context())

	detail, err := h.complaintService.GetComplaintDetail(id, userID, role)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, detail)
}

func (h *ComplaintHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "ID pengaduan tidak valid")
		return
	}

	var req model.UpdateComplaintRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Data pembaruan tidak valid atau kategori tidak aktif")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}

	updated, err := h.complaintService.UpdateComplaint(id, userID, req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, updated)
}

func (h *ComplaintHandler) writeError(w http.ResponseWriter, err error) {
	var appErr *service.AppError
	if errors.As(err, &appErr) {
		response.Error(w, appErr.Status, appErr.Message)
		return
	}
	response.InternalError(w, err)
}