package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesCompanyContent(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	CompanyContentRepository := repositories.NewCompanyContentRepositoryDB(db)
	CompanyContentService := services.NewCompanyContentService(CompanyContentRepository)
	CompanyContentHandler := handlers.NewCompanyContentHandler(CompanyContentService)

	app.Post("/create-company-content", CompanyContentHandler.CreateCompanyContentHandler)
	app.Post("/create-content-image-news", CompanyContentHandler.CreateContentImageNewHandler)
	app.Get("/get-company-content", CompanyContentHandler.GetAllCompanyContent)
	app.Get("/get-content-image-news", CompanyContentHandler.GetAllContentImageNewHandler)
	app.Get("/get-by-company-type", CompanyContentHandler.GetCompanyContentByCompanyContentTypeHandler)
	app.Get("/get-by-company-content-name", CompanyContentHandler.GetCompanyContentByLinkURLHandler)
	app.Get("/get-company-content-by-id/:company_content_id", CompanyContentHandler.GetCompanyContentByIDHandler)
	app.Patch("/update-by-id/:company_content_id", CompanyContentHandler.UpdateContentHandler)
	app.Delete("/delete-by-id/:company_content_id", CompanyContentHandler.DeleteContentImageHandler)
	app.Delete("/delete-company-content/:company_content_id", CompanyContentHandler.DeleteCompanyContentHandler)

	return app
}
