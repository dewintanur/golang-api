package services

import (
	"golang-api/models"
	"golang-api/repositories"
)

func CreatePaket(p models.PaketData) models.PaketData {
	return repositories.CreatePaket(p)
}

func GetAllPaket() []models.PaketData {
	return repositories.GetAllPaket()
}

func GetPaketByID(id string) (models.PaketData, error) {
	return repositories.GetPaketByID(id)
}
