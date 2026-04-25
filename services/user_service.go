package services

import (
	"golang-api/models"
	"golang-api/repositories"
)

func CreateUser(user models.User) models.User {
	return repositories.CreateUser(user)
}

func GetAllUsers() []models.User {
	return repositories.GetAllUsers()
}

func GetUserByID(id string) (models.User, error) {
	return repositories.GetUserByID(id)
}

func UpdateUser(user models.User) models.User {
	return repositories.UpdateUser(user)
}

func DeleteUser(user models.User) {
	repositories.DeleteUser(user)
}
