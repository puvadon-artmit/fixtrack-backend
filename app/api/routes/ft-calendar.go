package api

import (
	"backend/internal/core/services"
	"backend/internal/handlers"
	"backend/internal/repositories"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RoutesCalendar(db *gorm.DB) *fiber.App {
	if db == nil {
		panic("database connection is nil")
	}

	app := fiber.New()

	CalendarRepository := repositories.NewCalendarRepositoryDB(db)
	CalendarService := services.NewCalendarService(CalendarRepository)
	CalendarHandler := handlers.NewCalendarHandler(CalendarService)

	app.Post("/create-calendar", CalendarHandler.CreateCalendarsHandler)
	app.Get("/get-all-calendar", CalendarHandler.GetAllCalendarHandler)
	app.Get("/get-all-calendar-admmin", CalendarHandler.GetAllCalendarAdminserHandler)
	app.Get("/get-by-date", CalendarHandler.GetCalendarByTypeCalendarHandler)
	app.Get("/get-calendar-by-id/:calendar_id", CalendarHandler.GetCalendarByIDHandler)
	app.Patch("/update-calendar/:calendar_id", CalendarHandler.UpdateCalendarHandler)
	app.Delete("/delete-calendar/:calendar_id", CalendarHandler.DeleteCalendarHandler)

	return app
}
