package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesJobPosition(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	JobPositionRepository := repositories.NewJobPositionRepositoryDB(db)
	JobPositionService := services.NewJobPositionService(JobPositionRepository)
	JobPositionHandler := handlers.NewJobPositionHandler(JobPositionService)

	app.Post("/create-job-position", JobPositionHandler.CreateJobPositionHandler)
	app.Get("/get-all-job-position", JobPositionHandler.GetAllJobPositionHandler)
	app.Get("/get-job-position-addmin", JobPositionHandler.GetAllJobPositionAdminHandler)
	app.Get("/get-job-position-by-id/:job_position_id", JobPositionHandler.GetJobPositionByIDHandler)
	app.Patch("/update-job-position/:job_position_id", JobPositionHandler.UpdateJobPositionHandler)
	app.Delete("/delete-job-position/:job_position_id", JobPositionHandler.DeleteJobPositionHandler)

	return app
}
