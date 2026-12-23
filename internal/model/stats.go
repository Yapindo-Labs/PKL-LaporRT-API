package model

type StatusStats struct {
	Pending    int `json:"pending"`
	InProgress int `json:"in_progress"`
	Done       int `json:"done"`
}

type CategoryStat struct {
	CategoryID   int64  `json:"category_id"`
	CategoryName string `json:"category_name"`
	Total        int    `json:"total"`
}

type DailyStat struct {
	Date  string `json:"date"`
	Total int    `json:"total"`
}

type AdminStats struct {
	ByStatus   StatusStats    `json:"by_status"`
	ByCategory []CategoryStat `json:"by_category"`
	Last7Days  []DailyStat    `json:"last_7_days"`
}