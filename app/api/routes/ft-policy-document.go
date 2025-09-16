package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesPolicyDocuments(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	PolicyDocumentsRepository := repositories.NewPolicyDocumentRepositoryDB(db)
	PolicyDocumentsService := services.NewPolicyDocumentService(PolicyDocumentsRepository)
	PolicyDocumentsHandler := handlers.NewPolicyDocumentsHandler(PolicyDocumentsService)

	app.Post("/create-policy-document", PolicyDocumentsHandler.CreatePolicyDocumentsHandler)
	app.Get("/get-all-policy-document", PolicyDocumentsHandler.GetAllPolicyDocumentsHandler)
	app.Get("/get-policy-document-admin", PolicyDocumentsHandler.GetAllPolicyDocumentsAdminHandler)
	app.Get("/get-by-id/:policy_document_id", PolicyDocumentsHandler.GetPolicyDocumentByIDHandler)
	app.Patch("/update-document/:policy_document_id", PolicyDocumentsHandler.UpdatePolicyDocumentHandler)
	app.Delete("/delete-policy-document/:policy_document_id", PolicyDocumentsHandler.DeletePolicyDocumentsHandler)

	return app
}
