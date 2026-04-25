package repositories

import (
	"golang-api/config"
	"golang-api/models"
)

func CreateTransaksi(t models.Transaksi) models.Transaksi {
	config.DB.Create(&t)
	return t
}

func GetAllTransaksi() []models.Transaksi {
	var t []models.Transaksi
	config.DB.Find(&t)
	return t
}
