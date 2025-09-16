package domains

import (
	"time"

	"gorm.io/gorm"
)

type CompanyVideo struct {
	CompanyVideoID   string `gorm:"type:uuid;primaryKey"`
	CompanyVideoName string
	CoverVideo       string
	CompanyVideoType string
	VideoLink        string
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt
}
