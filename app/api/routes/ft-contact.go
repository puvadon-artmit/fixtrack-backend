package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesContact(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	ContactRepository := repositories.NewContactRepositoryDB(db)
	ContactService := services.NewContactService(ContactRepository)
	ContactHandler := handlers.NewContactHandler(ContactService)

	app.Post("/create-contact", ContactHandler.CreateContactHandler)
	app.Get("/get-all-contact-list", ContactHandler.GetAllContactHandler)

	return app
}
