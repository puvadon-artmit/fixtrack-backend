package domains

import (
	"time"

	"gorm.io/gorm"
)

type EmailAlert struct {
	EmailAlertID string `gorm:"type:uuid;primaryKey"`
	FullName     string
	Email        string
	Country      string
	Occupation   string
	JobPosition  string
	Industry     string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}
