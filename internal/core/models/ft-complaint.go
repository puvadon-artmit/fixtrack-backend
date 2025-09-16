package models

import (
	"time"

	"gorm.io/gorm"
)

type ComplaintResp struct {
	ComplaintID      string         `json:"complaint_id"`
	FullName         string         `json:"full_name"`
	Email            string         `json:"email"`
	Phone            string         `json:"phone"`
	ComplaintTopic   string         `json:"complaint_topic"`
	ComplaintDetail  string         `json:"complaint_detail"`
	FileUpload       string         `json:"file_upload"`
	ComplaintConsent string         `json:"complaint_consent"`
	Status           string         `json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"deleted_at"`
}

type ComplaintReq struct {
	ComplaintID      string         `json:"complaint_id"`
	FullName         string         `json:"full_name"`
	Email            string         `json:"email"`
	Phone            string         `json:"phone"`
	ComplaintTopic   string         `json:"complaint_topic"`
	ComplaintDetail  string         `json:"complaint_detail"`
	ComplaintConsent string         `json:"complaint_consent"`
	FileUpload       string         `json:"file_upload"`
	Status           string         `json:"status"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"deleted_at"`
}
