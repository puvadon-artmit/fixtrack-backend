package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesWhistleBlowings(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	WhistleBlowingsRepository := repositories.NewWhistleBlowingRepositoryDB(db)
	WhistleBlowingsService := services.NewWhistleBlowingService(WhistleBlowingsRepository)
	WhistleBlowingsHandler := handlers.NewWhistleBlowingsHandler(WhistleBlowingsService)

	app.Post("/create-whistle-blowing", WhistleBlowingsHandler.CreateWhistleBlowingsHandler)
	app.Get("/get-all-whistle-blowing", WhistleBlowingsHandler.GetAllWhistleBlowingsHandler)

	return app
}
