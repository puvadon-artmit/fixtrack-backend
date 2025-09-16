package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesComplaint(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	ComplaintRepository := repositories.NewComplaintRepositoryDB(db)
	ComplaintService := services.NewComplaintService(ComplaintRepository)
	ComplaintHandler := handlers.NewComplaintHandler(ComplaintService)

	app.Post("/create-complaint", ComplaintHandler.CreateComplaintHandler)
	app.Get("/get-all-complaint", ComplaintHandler.GetAllComplaintsHandler)

	return app
}
