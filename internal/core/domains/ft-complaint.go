package domains

import (
	"time"

	"gorm.io/gorm"
)

type Complaint struct {
	ComplaintID      string `gorm:"type:uuid;primaryKey"`
	FullName         string
	Email            string
	Phone            string
	ComplaintTopic   string
	ComplaintDetail  string
	FileUpload       string
	ComplaintConsent string
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	DeletedAt        gorm.DeletedAt
}
