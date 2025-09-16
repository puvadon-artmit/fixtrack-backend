package domains

import (
	"time"

	"gorm.io/gorm"
)

type BoardMeet struct {
	BoardMeetID     string `gorm:"type:uuid;primaryKey"`
	MeetingName     string
	MeetingCategory string
	DocumentLink    string
	FileSize        string
	Year            int64
	Status          string
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt
}
