package handler

import (
	"net/http"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/service"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/pkg/response"
)

type StatsHandler struct {
	statsService *service.StatsService
}

func NewStatsHandler(statsService *service.StatsService) *StatsHandler {
	return &StatsHandler{statsService: statsService}
}

func (h *StatsHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.statsService.GetAdminStats()
	if err != nil {
		response.InternalError(w, err)
		return
	}

	response.JSON(w, http.StatusOK, stats)
}