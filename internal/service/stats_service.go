package service

import (
	"time"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/repository"
)

type StatsService struct {
	statsRepo *repository.StatsRepository
}

func NewStatsService(statsRepo *repository.StatsRepository) *StatsService {
	return &StatsService{statsRepo: statsRepo}
}

func (s *StatsService) GetAdminStats() (*model.AdminStats, error) {
	return s.statsRepo.GetAdminStats(time.Now().UTC())
}