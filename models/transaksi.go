package models

import "time"

type Transaksi struct {
	ID          uint `gorm:"primaryKey"`
	UserID      uint `json:"user_id"`
	PaketDataID uint `json:"paket_data_id"`
	Price       int  `json:"price"`
	CreatedAt   time.Time
}
