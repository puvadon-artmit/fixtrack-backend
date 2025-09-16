package domains

import (
	"time"

	"gorm.io/gorm"
)

type Milestone struct {
	MilestoneID    string `gorm:"type:uuid;primaryKey"`
	Month          string
	Year           int
	Detail         string
	MilestoneImage string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt
}
