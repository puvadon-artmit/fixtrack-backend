package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesOnlineDocument(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	OnlineDocumentRepository := repositories.NewOnlineDocumentRepositoryDB(db)
	OnlineDocumentService := services.NewOnlineDocumentService(OnlineDocumentRepository)
	OnlineDocumentHandler := handlers.NewOnlineDocumentHandler(OnlineDocumentService)

	app.Post("/create-online-document", OnlineDocumentHandler.CreateOnlineDocumentHandler)
	app.Get("/get-all-online-document", OnlineDocumentHandler.GetAllOnlineDocumentHandler)
	app.Get("/get-by-type-online-document", OnlineDocumentHandler.GetOnlineDocumentByTypeOnlineDocumentHandler)
	app.Get("/get-by-neme-online-document", OnlineDocumentHandler.GetOnlineDocumentByOnlineDocumentNameHandler)

	app.Get("/get-by-id/:online_document_id", OnlineDocumentHandler.GetOnlineDocumentByIDHandler)
	app.Patch("/update-online-document/:online_document_id", OnlineDocumentHandler.UpdatePolicyDocumentHandler)
	app.Delete("/delete-online-document/:online_document_id", OnlineDocumentHandler.DeleteOnlineDocumentHandler)
	app.Get("/get-online-document-admin", OnlineDocumentHandler.GetAllOnlineDocumentAdminHandler)

	return app
}
