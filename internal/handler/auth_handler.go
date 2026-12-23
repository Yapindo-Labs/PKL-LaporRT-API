package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/middleware"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/service"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format request JSON tidak valid")
		return
	}

	user, err := h.authService.Register(req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format request JSON tidak valid")
		return
	}

	res, err := h.authService.Login(req)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}

	user, err := h.authService.GetProfile(userID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func (h *AuthHandler) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "Token tidak valid atau telah kedaluwarsa")
		return
	}

	var req model.UpdatePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Format request JSON tidak valid")
		return
	}

	if err := h.authService.UpdatePassword(userID, req); err != nil {
		h.writeError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Password berhasil diperbarui",
	})
}

func (h *AuthHandler) writeError(w http.ResponseWriter, err error) {
	var appErr *service.AppError
	if errors.As(err, &appErr) {
		response.Error(w, appErr.Status, appErr.Message)
		return
	}
	response.InternalError(w, err)
}