package domains

import (
	"time"

	"gorm.io/gorm"
)

type InvestorDoc struct {
	InvestorDocID   string `gorm:"type:uuid;primaryKey"`
	InvestorDocName string
	DocumentLink    string
	TypeDocument    string
	Year            int64
	Status          string
	FileSize        string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}
