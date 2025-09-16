package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesInvestorDoc(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	InvestorDocRepository := repositories.NewInvestorDocRepositoryDB(db)
	InvestorDocService := services.NewInvestorDocService(InvestorDocRepository)
	InvestorDocHandler := handlers.NewInvestorDocHandler(InvestorDocService)

	app.Post("/create-investor-doc", InvestorDocHandler.CreateInvestorDocHandler)
	app.Get("/get-all-investor-doc", InvestorDocHandler.GetAllInvestorDocsHandler)
	app.Get("/get-investor-doc-admin", InvestorDocHandler.GetAllInvestorDocAdminHandler)
	app.Get("/investor-docs-download", InvestorDocHandler.GetInvestorDocsZipHandler)
	app.Get("/get-by-id/:investor_doc_id", InvestorDocHandler.GetInvestorDocByIDHandler)
	app.Patch("/update-investor-doc/:investor_doc_id", InvestorDocHandler.UpdateDocumentHandler)
	app.Delete("/delete-investor-doc/:investor_doc_id", InvestorDocHandler.DeleteInvestorDocHandler)

	return app
}
