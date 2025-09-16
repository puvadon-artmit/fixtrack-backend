package ports

import "backend/internal/core/domains"

type CalendarRepository interface {
	CreateCalendar(Calendar *domains.Calendar) error
	GetAllCalendar() ([]domains.Calendar, error)
	GetCalendarByDate(date string) ([]domains.Calendar, error)
	GetCalendarByID(calendarID string) ([]domains.Calendar, error)
	UpdateCalendar(calendarID string, updatedFields map[string]interface{}) error
	DeleteCalendar(calendarID string) error
}
