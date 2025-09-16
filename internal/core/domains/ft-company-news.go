package domains

import (
	"time"

	"gorm.io/gorm"
)

type CompanyNews struct {
	CompanyNewsID    string `gorm:"type:uuid;primaryKey"`
	CompanyNewsName  string
	CompanyNewsImage string
	CompanyNewsType  string
	CompanyContent   string
	DocumentLink     string
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt
}
