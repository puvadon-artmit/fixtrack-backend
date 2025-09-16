package domains

import (
	"time"

	"gorm.io/gorm"
)

type JobPosition struct {
	JobPositionID string `gorm:"type:uuid;primaryKey"`
	JobPosition   string
	Location      string
	Description   string
	Panel         string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     gorm.DeletedAt
}
