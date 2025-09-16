package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesCompanyNews(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("Database connection is nil")
	}

	app := fiber.New()

	CompanyNewsRepository := repositories.NewCompanyNewsRepositoryDB(db)
	CompanyNewservice := services.NewCompanyNewservice(CompanyNewsRepository)
	CompanyNewsHandler := handlers.NewCompanyNewsHandler(CompanyNewservice)

	app.Get("/get-company-news", CompanyNewsHandler.GetAllInsuranceCompanies)
	app.Get("/get-by-type", CompanyNewsHandler.GetCompanyNewsByCompanyNewsTypeHandler)
	// app.Get("/get-company-new-by-type", CompanyNewsHandler.GetCompanyNewsByTypeHandler)
	app.Get("/get-company-new-by-name", CompanyNewsHandler.GetCompanyNewByNameHandler)
	app.Get("/get-by-name-and-type", CompanyNewsHandler.GetCompanyNewsByNameAndTypeHandler)
	app.Post("/create-company-new", CompanyNewsHandler.CreateCompanyNews)
	// app.Post("/create-content", CompanyNewsHandler.CreateContentCompanyNewsHandler)
	// app.Get("/count-company-new", CompanyNewsHandler.CountCompanyNewsByTypeHandler)
	// app.Get("/get-by-id/:id", CompanyNewsHandler.GetCompanyNewsByIDHandler)
	// app.Get("/get-content-by-company-new-id/:id", CompanyNewsHandler.GetContentByIDHandler)
	// app.Get("/get-company-news-list", CompanyNewsHandler.GetCompanyNewsConfigNamesHandler)
	app.Get("/get-by-type-admin", CompanyNewsHandler.GetAllCompanyNewsAdminHandler)
	app.Patch("/update-company-new/:id", CompanyNewsHandler.UpdateCompanyNewsHandler)

	return app
}
