package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesCompanyVideo(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	CompanyVideoRepository := repositories.NewCompanyVideoRepositoryDB(db)
	CompanyVideoService := services.NewCompanyVideoService(CompanyVideoRepository)
	CompanyVideoHandler := handlers.NewCompanyVideoHandler(CompanyVideoService)

	app.Post("/create-company-video", CompanyVideoHandler.CreateCompanyVideosHandler)
	app.Get("/get-all-company-video", CompanyVideoHandler.GetAllCompanyVideoHandler)
	app.Get("/get-all-by-admin", CompanyVideoHandler.GetAllCompanyVideoAdminHandler)
	app.Get("/get-by-type", CompanyVideoHandler.GetCompanyVideoByTypeCompanyVideoHandler)
	app.Get("/get-by-id/:company_video_id", CompanyVideoHandler.GetCompanyVideoByIDHandler)
	app.Patch("/update-by-id/:company_video_id", CompanyVideoHandler.UpdateCompanyVideoHandler)
	app.Delete("/delete-company-video/:company_video_id", CompanyVideoHandler.DeleteCompanyVideoHandler)

	return app
}
