package models

type PaketData struct {
	ID           uint   `gorm:"primaryKey"`
	Name         string `json:"name"`
	Price        int    `json:"price"`
	Quota        int    `json:"quota"`
	ActivePeriod int    `json:"active_period"`
}
