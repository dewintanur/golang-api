package services

import (
	"golang-api/models"
	"golang-api/repositories"
)

func CreateTransaksi(t models.Transaksi) models.Transaksi {
	return repositories.CreateTransaksi(t)
}

func GetAllTransaksi() []models.Transaksi {
	return repositories.GetAllTransaksi()
}
