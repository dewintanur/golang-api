package repositories

import (
	"golang-api/config"
	"golang-api/models"
)

func CreateUser(user models.User) models.User {
	config.DB.Create(&user)
	return user
}

func GetAllUsers() []models.User {
	var users []models.User
	config.DB.Find(&users)
	return users
}

func GetUserByID(id string) (models.User, error) {
	var user models.User
	err := config.DB.First(&user, id).Error
	return user, err
}

func UpdateUser(user models.User) models.User {
	config.DB.Save(&user)
	return user
}

func DeleteUser(user models.User) {
	config.DB.Delete(&user)
}
