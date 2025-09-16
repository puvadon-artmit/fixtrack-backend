package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type CalendarRepositoryDB struct {
	db *gorm.DB
}

func NewCalendarRepositoryDB(db *gorm.DB) ports.CalendarRepository {
	// if err := db.AutoMigrate(&domains.Calendar{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return CalendarRepositoryDB{db: db}
}

func (r CalendarRepositoryDB) CreateCalendar(Calendar *domains.Calendar) error {
	return r.db.Create(Calendar).Error
}

func (r CalendarRepositoryDB) GetAllCalendar() ([]domains.Calendar, error) {
	var Calendar []domains.Calendar
	tx := r.db.Find(&Calendar)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy Calendar : %v", tx.Error)
	}
	return Calendar, nil
}

func (r CalendarRepositoryDB) GetCalendarByDate(date string) ([]domains.Calendar, error) {
	var Calendar []domains.Calendar
	tx := r.db.Where("date = ?", date).Find(&Calendar)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving Calendar by type_Calendar: %v", tx.Error)
	}
	return Calendar, nil
}

func (r CalendarRepositoryDB) GetCalendarByID(calendarID string) ([]domains.Calendar, error) {
	var calendars []domains.Calendar
	if err := r.db.Where("calendar_id = ?", calendarID).Find(&calendars).Error; err != nil {
		return nil, err
	}
	return calendars, nil
}

// func (r CalendarRepositoryDB) UpdateCalendar(calendarID string, updatedFields map[string]interface{}) error {
// 	var Content domains.Calendar
// 	if err := r.db.First(&Content, "calendar_id = ?", calendarID).Error; err != nil {
// 		return err
// 	}

// 	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
// 		return err
// 	}

// 	return nil
// }

func (r CalendarRepositoryDB) UpdateCalendar(calendarID string, updatedFields map[string]interface{}) error {
	var Content domains.Calendar
	if err := r.db.First(&Content, "calendar_id = ?", calendarID).Error; err != nil {
		return err
	}

	if updatedFields["created_at"] == "" {
		delete(updatedFields, "created_at")
	}
	if updatedFields["updated_at"] == "" {
		delete(updatedFields, "updated_at")
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r CalendarRepositoryDB) DeleteCalendar(calendarID string) error {
	var Content domains.Calendar
	if err := r.db.First(&Content, "calendar_id = ?", calendarID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
