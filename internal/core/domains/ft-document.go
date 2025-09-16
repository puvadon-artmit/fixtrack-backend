package domains

import (
	"time"

	"gorm.io/gorm"
)

type Document struct {
	DocumentID   string `gorm:"type:uuid;primaryKey"`
	DocumentName string
	DocumentLink string
	TypeDocument string
	FileSize     string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}
