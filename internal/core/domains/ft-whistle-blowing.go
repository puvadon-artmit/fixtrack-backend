package domains

import (
	"time"

	"gorm.io/gorm"
)

type WhistleBlowing struct {
	WhistleBlowingID      string `gorm:"type:uuid;primaryKey"`
	DisclosureInformation string
	FullName              string
	Email                 string
	Telephone             string
	Topic                 string
	ComplaintDetail       string
	ComplaintFile         string
	Status                string
	CreatedAt             time.Time
	UpdatedAt             time.Time
	DeletedAt             gorm.DeletedAt
}
