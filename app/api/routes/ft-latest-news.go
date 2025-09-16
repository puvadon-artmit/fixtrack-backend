package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesLatestNews(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	LatestNewsRepository := repositories.NewLatestNewsRepositoryDB(db)
	LatestNewsService := services.NewLatestNewsService(LatestNewsRepository)
	LatestNewsHandler := handlers.NewLatestNewsHandler(LatestNewsService)

	app.Post("/create-latest-news", LatestNewsHandler.CreateLatestNewsHandler)
	app.Get("/get-all-latest-news", LatestNewsHandler.GetAllLatestNewsHandler)
	app.Get("/get-latest-news-admin", LatestNewsHandler.GetAllLatestNewsAdminHandler)
	app.Get("/get-by-id/:latest_news_id", LatestNewsHandler.GetLatestNewByIDHandler)
	app.Patch("/update-latest-news/:latest_news_id", LatestNewsHandler.UpdateLatestNewHandler)
	app.Delete("/delete-latest-news/:latest_news_id", LatestNewsHandler.DeleteLatestNewsHandler)

	return app
}
