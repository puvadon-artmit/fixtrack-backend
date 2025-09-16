package domains

import (
	"time"

	"gorm.io/gorm"
)

type Company struct {
	CompanyID   string `gorm:"type:uuid;primaryKey"`
	Company     string
	Branch      string
	Address     string
	Location    string
	PhoneNumber string
	Fax         string
	SocialLink  string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt
}
