package domains

import (
	"time"

	"gorm.io/gorm"
)

type IRContact struct {
	IRContactID string `gorm:"type:uuid;primaryKey"`
	FullName    string
	Telephone   string
	Email       string
	Address     string
	Section     string
	Message     string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
}
