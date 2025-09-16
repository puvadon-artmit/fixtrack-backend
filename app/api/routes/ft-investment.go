package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesInvestment(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	InvestmentRepository := repositories.NewInvestmentRepositoryDB(db)
	InvestmentService := services.NewInvestmentService(InvestmentRepository)
	InvestmentHandler := handlers.NewInvestmentHandler(InvestmentService)

	app.Post("/create-investment", InvestmentHandler.CreateInvestmentHandler)
	app.Get("/get-all-investment", InvestmentHandler.GetAllInvestmentsHandler)
	app.Post("/date-range", InvestmentHandler.GetInvestmentsByDateRange)

	return app
}
