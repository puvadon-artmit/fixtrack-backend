package domains

import (
	"time"

	"gorm.io/gorm"
)

type CompanyContent struct {
	CompanyContentID     string `gorm:"type:uuid;primaryKey"`
	CompanyContentName   string
	CompanyContentDetail string
	CompanyContentImage  string
	CompanyContentType   string
	DisplayConditions    string
	Status               string
	LinkURL              string
	ContentImages        []ContentImage `gorm:"foreignKey:CompanyContentID;constraint:OnDelete:CASCADE;" json:"content_images"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
	DeletedAt            gorm.DeletedAt
}

type ContentImage struct {
	ContentImageID   string `gorm:"type:uuid;primaryKey"`
	CompanyContentID string
	ImageURL         string
}

type ContentImageNews struct {
	ContentImageNewsID string `gorm:"type:uuid;primaryKey"`
	ImageURL           string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	DeletedAt          gorm.DeletedAt
}
