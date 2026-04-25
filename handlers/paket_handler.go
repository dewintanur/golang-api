package handlers

import (
	"golang-api/models"
	"golang-api/services"

	"github.com/gofiber/fiber/v2"
)

func CreatePaket(c *fiber.Ctx) error {
	p := new(models.PaketData)

	if err := c.BodyParser(p); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "Invalid"})
	}

	return c.JSON(services.CreatePaket(*p))
}

func GetAllPaket(c *fiber.Ctx) error {
	return c.JSON(services.GetAllPaket())
}

func GetPaketByID(c *fiber.Ctx) error {
	p, err := services.GetPaketByID(c.Params("id"))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "Not found"})
	}
	return c.JSON(p)
}
