package repository

import (
	"database/sql"
	"time"

	"github.com/Yapindo-Labs/PKL-LaporRT-API/internal/model"
)

type StatsRepository struct {
	db *sql.DB
}

func NewStatsRepository(db *sql.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

func (r *StatsRepository) GetAdminStats(now time.Time) (*model.AdminStats, error) {
	byStatus, err := r.countByStatus()
	if err != nil {
		return nil, err
	}

	byCategory, err := r.countByCategory()
	if err != nil {
		return nil, err
	}

	last7Days, err := r.countLast7DaysWIB(now)
	if err != nil {
		return nil, err
	}

	return &model.AdminStats{
		ByStatus:   byStatus,
		ByCategory: byCategory,
		Last7Days:  last7Days,
	}, nil
}

func (r *StatsRepository) countByStatus() (model.StatusStats, error) {
	rows, err := r.db.Query(`
		SELECT status, COUNT(1)
		FROM complaints
		GROUP BY status
	`)
	if err != nil {
		return model.StatusStats{}, err
	}
	defer rows.Close()

	var stats model.StatusStats
	for rows.Next() {
		var status string
		var total int
		if err := rows.Scan(&status, &total); err != nil {
			return model.StatusStats{}, err
		}

		switch status {
		case "pending":
			stats.Pending = total
		case "in_progress":
			stats.InProgress = total
		case "done":
			stats.Done = total
		}
	}
	if err := rows.Err(); err != nil {
		return model.StatusStats{}, err
	}

	return stats, nil
}

func (r *StatsRepository) countByCategory() ([]model.CategoryStat, error) {
	rows, err := r.db.Query(`
		SELECT
			cat.id,
			cat.name,
			COUNT(c.id) AS total
		FROM categories cat
		LEFT JOIN complaints c ON c.category_id = cat.id
		GROUP BY cat.id, cat.name
		ORDER BY total DESC, cat.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []model.CategoryStat{}
	for rows.Next() {
		var item model.CategoryStat
		if err := rows.Scan(&item.CategoryID, &item.CategoryName, &item.Total); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *StatsRepository) countLast7DaysWIB(now time.Time) ([]model.DailyStat, error) {
	wibLoc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		wibLoc = time.FixedZone("WIB", 7*60*60)
	}

	nowWIB := now.In(wibLoc)
	startDateWIB := nowWIB.AddDate(0, 0, -6).Format("2006-01-02")
	endDateWIB := nowWIB.Format("2006-01-02")

	rows, err := r.db.Query(`
		SELECT
			date(created_at, '+7 hours') AS day_wib,
			COUNT(1) AS total
		FROM complaints
		WHERE date(created_at, '+7 hours') BETWEEN ? AND ?
		GROUP BY day_wib
		ORDER BY day_wib ASC
	`, startDateWIB, endDateWIB)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	countsByDate := make(map[string]int, 7)
	for rows.Next() {
		var day string
		var total int
		if err := rows.Scan(&day, &total); err != nil {
			return nil, err
		}
		countsByDate[day] = total
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	last7Days := make([]model.DailyStat, 0, 7)
	for i := 6; i >= 0; i-- {
		dateStr := nowWIB.AddDate(0, 0, -i).Format("2006-01-02")
		last7Days = append(last7Days, model.DailyStat{
			Date:  dateStr,
			Total: countsByDate[dateStr],
		})
	}

	return last7Days, nil
}