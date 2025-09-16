package domains

import (
	"time"

	"gorm.io/gorm"
)

type OnlineDocument struct {
	OnlineDocumentID       string `gorm:"type:uuid;primaryKey"`
	OnlineDocumentName     string
	OnlineDocumentCategory string
	OnlineDocumentLink     string
	DocumentLink           string
	FileSize               string
	Status                 string
	CreatedAt              time.Time
	UpdatedAt              time.Time
	DeletedAt              gorm.DeletedAt
}
