package domains

import (
	"time"

	"gorm.io/gorm"
)

type LatestNews struct {
	LatestNewsID string `gorm:"type:uuid;primaryKey"`
	NewsTitle    string
	NewsDocument string
	FileSize     string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt
}
