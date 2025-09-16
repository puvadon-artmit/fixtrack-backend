package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesMilestone(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	MilestoneRepository := repositories.NewMilestoneRepositoryDB(db)
	MilestoneService := services.NewMilestoneService(MilestoneRepository)
	MilestoneHandler := handlers.NewMilestoneHandler(MilestoneService)

	app.Post("/create-milestone", MilestoneHandler.CreateMilestoneHandler)
	app.Get("/get-all-milestone", MilestoneHandler.GetAllMilestonesHandler)
	app.Get("/get-milestone-admin", MilestoneHandler.GetAllAdminMilestonesHandler)
	app.Get("/get-by-id/:milestone_id", MilestoneHandler.GetMilestoneByIDHandler)
	app.Patch("/update-milestone/:milestone_id", MilestoneHandler.UpdateLatestNewHandler)
	app.Delete("/delete-milestone/:milestone_id", MilestoneHandler.DeleteMilestoneHandler)

	return app
}
