package models

import (
	"time"

	"gorm.io/gorm"
)

type WhistleBlowingResp struct {
	WhistleBlowingID      string         `json:"whistle_blowing_id"`
	DisclosureInformation string         `json:"disclosure_information"`
	FullName              string         `json:"full_name"`
	Email                 string         `json:"email"`
	Telephone             string         `json:"telephone"`
	Topic                 string         `json:"topic"`
	ComplaintDetail       string         `json:"complaint_detail"`
	ComplaintFile         string         `json:"complaint_file"`
	Status                string         `json:"status"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index"`
}

type WhistleBlowingReq struct {
	DisclosureInformation string         `json:"disclosure_information"`
	FullName              string         `json:"full_name"`
	Email                 string         `json:"email"`
	Telephone             string         `json:"telephone"`
	Topic                 string         `json:"topic"`
	ComplaintDetail       string         `json:"complaint_detail"`
	ComplaintFile         string         `json:"complaint_file"`
	Status                string         `json:"status"`
	CreatedAt             time.Time      `json:"created_at"`
	UpdatedAt             time.Time      `json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index"`
}
