package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"

	"github.com/gofiber/fiber/v2"
)

func RoutesAIChat() *fiber.App {
	app := fiber.New()

	BoardMeetService := services.NewAIChatService(nil)
	BoardMeetHandler := handlers.NewAIChatHandler(BoardMeetService)

	app.Post("/ask-ai", BoardMeetHandler.AskAI)

	return app
}
