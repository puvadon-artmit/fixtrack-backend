package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesExecutiveBoard(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	ExecutiveBoardRepository := repositories.NewExecutiveBoardRepositoryDB(db)
	ExecutiveBoardService := services.NewExecutiveBoardService(ExecutiveBoardRepository)
	ExecutiveBoardHandler := handlers.NewExecutiveBoardHandler(ExecutiveBoardService)

	app.Post("/save-executive-board", ExecutiveBoardHandler.CreateExecutiveBoard)
	app.Get("/get-all-executive-board", ExecutiveBoardHandler.GetAllExecutiveBoardHandler)
	app.Get("/get-executive-by-name", ExecutiveBoardHandler.GetExecutiveBoardByName)
	app.Get("/get-executive-admin", ExecutiveBoardHandler.GetAllExecutiveBoardAdminHandler)
	app.Get("/get-by-id/:executive_board_id", ExecutiveBoardHandler.GetExecutiveBoardByIDHandler)
	app.Patch("/update-executive/:executive_board_id", ExecutiveBoardHandler.UpdateExecutiveBoardHandler)
	app.Delete("/delete-executive/:executive_board_id", ExecutiveBoardHandler.DeleteExecutiveBoardHandler)

	return app
}
