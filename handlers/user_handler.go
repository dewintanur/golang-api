package handlers

import (
	"golang-api/models"
	"golang-api/services"

	"github.com/gofiber/fiber/v2"
)

func CreateUser(c *fiber.Ctx) error {
	user := new(models.User)

	if err := c.BodyParser(user); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid input"})
	}

	if user.Name == "" || user.Phone == "" {
		return c.Status(400).JSON(fiber.Map{"error": "Field wajib diisi"})
	}

	return c.JSON(services.CreateUser(*user))
}

func GetAllUsers(c *fiber.Ctx) error {
	return c.JSON(services.GetAllUsers())
}

func GetUserByID(c *fiber.Ctx) error {
	user, err := services.GetUserByID(c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "User tidak ditemukan"})
	}
	return c.JSON(user)
}
