package handlers

import (
	"golang-api/models"
	"golang-api/services"

	"github.com/gofiber/fiber/v2"
)

func CreateTransaksi(c *fiber.Ctx) error {
	t := new(models.Transaksi)

	if err := c.BodyParser(t); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid"})
	}

	return c.JSON(services.CreateTransaksi(*t))
}

func GetAllTransaksi(c *fiber.Ctx) error {
	return c.JSON(services.GetAllTransaksi())
}
