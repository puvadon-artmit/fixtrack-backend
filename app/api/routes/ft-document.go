package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesDocument(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	DocumentRepository := repositories.NewDocumentRepositoryDB(db)
	DocumentService := services.NewDocumentService(DocumentRepository)
	DocumentHandler := handlers.NewDocumentHandler(DocumentService)

	app.Post("/create-document", DocumentHandler.CreateDocumentHandler)
	app.Get("/get-all-document", DocumentHandler.GetAllDocumentHandler)
	app.Get("/get-all-document-admin", DocumentHandler.GetAllDocumentAdminHandler)
	app.Get("/get-by-type-document", DocumentHandler.GetDocumentByTypeDocumentHandler)
	app.Get("/get-by-id/:document_id", DocumentHandler.GetDocumentAdminByIDHandler)
	app.Patch("/update-document/:document_id", DocumentHandler.UpdateDocumentHandler)
	app.Delete("/delete-document/:document_id", DocumentHandler.DeleteDocumentHandler)

	return app
}
