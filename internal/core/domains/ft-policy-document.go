package domains

import (
	"time"

	"gorm.io/gorm"
)

type PolicyDocuments struct {
	PolicyDocumentID string `gorm:"type:uuid;primaryKey"`
	TopicDocument    string
	FileSize         string
	FilePath         string
	Topic            string
	Status           string
	Panel            string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt
}
