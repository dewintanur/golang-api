package models

import "time"

type User struct {
	ID        uint   `gorm:"primaryKey"`
	Name      string `json:"name"`
	Phone     string `json:"phone"`
	CreatedAt time.Time
}
