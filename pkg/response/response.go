package response

import (
	"encoding/json"
	"log"
	"net/http"
)

type Meta struct {
	Page    int `json:"page"`
	PerPage int `json:"per_page"`
	Total   int `json:"total"`
}

type SuccessResponse struct {
	Data any   `json:"data"`
	Meta *Meta `json:"meta,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func JSON(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, SuccessResponse{
		Data: data,
	})
}

func JSONWithMeta(w http.ResponseWriter, status int, data any, meta Meta) {
	writeJSON(w, status, SuccessResponse{
		Data: data,
		Meta: &meta,
	})
}

func Error(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, ErrorResponse{
		Error: message,
	})
}

// InternalError mencatat detail error ke log server dan menampilkan pesan generik ke pengguna.
func InternalError(w http.ResponseWriter, err error) {
	if err != nil {
		log.Printf("[ERROR] %v\n", err)
	}
	Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server")
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("[ERROR] gagal encode json response: %v\n", err)
	}
}