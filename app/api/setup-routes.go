package api

import (
	routes "backend/app/api/routes"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"gorm.io/gorm"
)

func SetupRoutes(app *fiber.App, db *gorm.DB) {
	if db == nil {
		panic("Database connection is nil")
	}

	api := app.Group("/api", logger.New())
	api.Mount("/milestone", routes.RoutesMilestone(db))
	api.Mount("/policy-document", routes.RoutesPolicyDocuments(db))
	api.Mount("/complaint", routes.RoutesComplaint(db))
	api.Mount("/investment", routes.RoutesInvestment(db))
	api.Mount("/company-news", routes.RoutesCompanyNews(db))
	api.Mount("/user", routes.RoutesUser(db))
	api.Mount("/executive-board", routes.RoutesExecutiveBoard(db))
	api.Mount("/company", routes.RoutesCompany(db))
	api.Mount("/contact", routes.RoutesContact(db))
	api.Mount("/latest-news", routes.RoutesLatestNews(db))
	api.Mount("/document", routes.RoutesDocument(db))
	api.Mount("/board-meet", routes.RoutesBoardMeet(db))
	api.Mount("/online-document", routes.RoutesOnlineDocument(db))
	api.Mount("/calendar", routes.RoutesCalendar(db))
	api.Mount("/email-alert", routes.RoutesEmailAlert(db))
	api.Mount("/whistle-blowing", routes.RoutesWhistleBlowings(db))
	api.Mount("/company-content", routes.RoutesCompanyContent(db))
	api.Mount("/company-video", routes.RoutesCompanyVideo(db))
	api.Mount("/investor-docs", routes.RoutesInvestorDoc(db))
	api.Mount("/job-position", routes.RoutesJobPosition(db))
	api.Mount("/ai-chat", routes.RoutesAIChat())
	api.Mount("/customer", routes.RoutesCustomer(db))
	api.Mount("/repair-order-list", routes.RoutesRepairOrderList(db))
}
