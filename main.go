package main

import (
	"golang-api/config"
	"golang-api/handlers"
	"golang-api/models"

	"github.com/gofiber/fiber/v2"
)

func main() {
	config.ConnectDB()

	config.DB.AutoMigrate(
		&models.User{},
		&models.PaketData{},
		&models.Transaksi{},
	)

	app := fiber.New()

	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"message": "API jalan 🚀"})
	})

	// USER
	app.Post("/users", handlers.CreateUser)
	app.Get("/users", handlers.GetAllUsers)
	app.Get("/users/:id", handlers.GetUserByID)

	// PAKET
	app.Post("/paket", handlers.CreatePaket)
	app.Get("/paket", handlers.GetAllPaket)
	app.Get("/paket/:id", handlers.GetPaketByID)

	// TRANSAKSI
	app.Post("/transaksi", handlers.CreateTransaksi)
	app.Get("/transaksi", handlers.GetAllTransaksi)

	app.Listen(":3000")
}
