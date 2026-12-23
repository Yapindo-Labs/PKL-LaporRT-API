package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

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

func (h *ComplaintHandler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}
	role := middleware.GetUserRole(r.Context())

	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Parameter query tidak valid (per_page maksimal 50)")
		return
	}

	page := 1
	if rawPage := strings.TrimSpace(query.Get("page")); rawPage != "" {
		parsedPage, err := strconv.Atoi(rawPage)
		if err != nil || parsedPage < 1 {
			response.Error(w, http.StatusBadRequest, "Parameter query tidak valid (per_page maksimal 50)")
			return
		}
		page = parsedPage
	}

	perPage := 10
	if rawPerPage := strings.TrimSpace(query.Get("per_page")); rawPerPage != "" {
		parsedPerPage, err := strconv.Atoi(rawPerPage)
		if err != nil || parsedPerPage < 1 || parsedPerPage > 50 {
			response.Error(w, http.StatusBadRequest, "Parameter query tidak valid (per_page maksimal 50)")
			return
		}
		perPage = parsedPerPage
	}

	status := strings.TrimSpace(query.Get("status"))
	if status != "" && status != "pending" && status != "in_progress" && status != "done" {
		response.Error(w, http.StatusBadRequest, "Parameter query tidak valid (per_page maksimal 50)")
		return
	}

	var categoryID *int64
	if rawCategoryID := strings.TrimSpace(query.Get("category_id")); rawCategoryID != "" {
		parsedCategoryID, err := strconv.ParseInt(rawCategoryID, 10, 64)
		if err != nil || parsedCategoryID <= 0 {
			response.Error(w, http.StatusBadRequest, "Parameter query tidak valid (per_page maksimal 50)")
			return
		}
		categoryID = &parsedCategoryID
	}

	q := strings.TrimSpace(query.Get("q"))

	items, meta, err := h.complaintService.ListComplaints(userID, role, model.ComplaintListFilter{
		Page:       page,
		PerPage:    perPage,
		Status:     status,
		CategoryID: categoryID,
		Query:      q,
	})
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSONWithMeta(w, http.StatusOK, items, meta)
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

func (h *ComplaintHandler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "ID pengaduan tidak valid")
		return
	}

	var req model.UpdateComplaintStatusRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Nilai status tidak valid")
		return
	}

	adminID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}

	updated, err := h.complaintService.UpdateComplaintStatus(id, adminID, req.Status)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, updated)
}

func (h *ComplaintHandler) ListResponses(w http.ResponseWriter, r *http.Request) {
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

	items, err := h.complaintService.ListComplaintResponses(id, userID, role)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, items)
}

func (h *ComplaintHandler) CreateResponse(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "ID pengaduan tidak valid")
		return
	}

	var req model.CreateComplaintResponseRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Isi tanggapan wajib diisi")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}
	role := middleware.GetUserRole(r.Context())

	created, err := h.complaintService.CreateComplaintResponse(id, userID, role, req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, created)
}

func (h *ComplaintHandler) writeError(w http.ResponseWriter, err error) {
	var appErr *service.AppError
	if errors.As(err, &appErr) {
		response.Error(w, appErr.Status, appErr.Message)
		return
	}
	response.InternalError(w, err)
}
