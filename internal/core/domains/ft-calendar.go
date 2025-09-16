package domains

import (
	"time"

	"gorm.io/gorm"
)

type Calendar struct {
	CalendarID string `gorm:"type:uuid;primaryKey"`
	PlanName   string
	PlanDetail string
	Date       string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  gorm.DeletedAt
}
