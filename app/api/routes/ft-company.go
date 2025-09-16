package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesCompany(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	CompanyRepository := repositories.NewCompanyRepositoryDB(db)
	CompanyService := services.NewCompanyService(CompanyRepository)
	CompanyHandler := handlers.NewCompanyHandler(CompanyService)

	app.Post("/create-company-list", CompanyHandler.CreateCompanysHandler)
	app.Get("/get-all-company-list", CompanyHandler.GetAllCompanyHandler)
	app.Get("/get-company-admin", CompanyHandler.GetAllCompanyAdminHandler)
	app.Get("/get-by-id/:company_id", CompanyHandler.GetCompanyByIDHandler)
	app.Patch("/update-company/:company_id", CompanyHandler.UpdateCompanyHandler)

	return app
}
