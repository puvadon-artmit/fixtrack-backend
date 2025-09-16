package domains

import (
	"time"

	"gorm.io/gorm"
)

type Contact struct {
	ContactID   string `gorm:"type:uuid;primaryKey"`
	FullName    string
	Email       string
	Address     string
	Section     string
	PhoneNumber string
	Message     string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
}
