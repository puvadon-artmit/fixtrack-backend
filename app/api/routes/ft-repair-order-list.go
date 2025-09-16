package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesRepairOrderList(db *gorm.DB) *fiber.App {

	repairOrderListRepo := repositories.NewRepairOrderListRepositoryDB(db)
	repairOrderListSrv := services.NewRepairOrderListService(repairOrderListRepo)
	repairOrderListHandler := handlers.NewRepairOrderListHandler(repairOrderListSrv)

	app := fiber.New()

	app.Post("/create-repair-request", repairOrderListHandler.CreateRepairRequestHandler)
	app.Post("/create-attachment", repairOrderListHandler.CreateAttachmentHandler)
	app.Post("/create-status-change", repairOrderListHandler.CreateStatusChangeHandler)
	app.Get("/get-repair-request-with-details", repairOrderListHandler.GetRepairRequestWithDetailsService)

	return app
}
