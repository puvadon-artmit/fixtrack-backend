package ports

import (
	"backend/internal/core/models"
)

type CalendarService interface {
	CreateCalendarService(req models.CalendarResp) error
	GetAllCalendarservice() ([]models.CalendarReq, error)
	GetCalendarByDateService(date string) ([]models.CalendarReq, error)
	GetAllCalendarAdminservice() ([]models.CalendarAdminReq, error)
	GetCalendarByIDService(CalendarID string) ([]models.CalendarAdminReq, error)
	UpdateCalendarService(CalendarID string, updatedFields map[string]interface{}) error
	DeleteCalendarService(calendarID string) error
}
