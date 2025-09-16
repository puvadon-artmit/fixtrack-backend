package models

import (
	"time"

	"gorm.io/gorm"
)

type CompanyResp struct {
	CompanyID   string    `json:"company_id"`
	Company     string    `json:"company"`
	Branch      string    `json:"branch"`
	Address     string    `json:"address"`
	Location    string    `json:"location"`
	PhoneNumber string    `json:"phone_number"`
	Fax         string    `json:"fax"`
	SocialLink  string    `json:"social_link"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type CompanytReq struct {
	CompanyID   string         `json:"company_id"`
	Company     string         `json:"company"`
	Branch      string         `json:"branch"`
	Address     string         `json:"address"`
	Location    string         `json:"location"`
	PhoneNumber string         `json:"phone_number"`
	Fax         string         `json:"fax"`
	SocialLink  string         `json:"social_link"`
	Status      string         `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at"`
}
