package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesBoardMeet(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	BoardMeetRepository := repositories.NewBoardMeetRepositoryDB(db)
	BoardMeetService := services.NewBoardMeetService(BoardMeetRepository)
	BoardMeetHandler := handlers.NewBoardMeetHandler(BoardMeetService)

	app.Post("/create-board-meet", BoardMeetHandler.CreateBoardMeetHandler)
	app.Get("/get-all-board-meet", BoardMeetHandler.GetAllBoardMeetHandler)
	app.Get("/get-board-meet-admin", BoardMeetHandler.GetAllBoardMeetAdminHandler)
	app.Get("/get-by-type-board-meet", BoardMeetHandler.GetBoardMeetByTypeBoardMeetHandler)
	app.Get("/get-by-id/:board_meet_id", BoardMeetHandler.GetBoardMeetByIDHandler)
	app.Patch("/update-board-meet/:board_meet_id", BoardMeetHandler.UpdateDocumentHandler)
	app.Delete("/delete-board-meet/:board_meet_id", BoardMeetHandler.DeleteBoardMeetHandler)

	return app
}
