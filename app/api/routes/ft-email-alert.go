package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesEmailAlert(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	EmailAlertRepository := repositories.NewEmailAlertRepositoryDB(db)
	EmailAlertService := services.NewEmailAlertService(EmailAlertRepository)
	EmailAlertHandler := handlers.NewEmailAlertHandler(EmailAlertService)

	app.Post("/create-email-alert", EmailAlertHandler.CreateEmailAlertHandler)
	app.Get("/get-all-email-alert", EmailAlertHandler.GetAllEmailAlertHandler)

	return app
}
