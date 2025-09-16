package models

import (
	"time"

	"gorm.io/gorm"
)

type ContactResp struct {
	ContactID   string    `json:"contact_id"`
	FullName    string    `json:"full_name"`
	Email       string    `json:"email"`
	Address     string    `json:"address"`
	Section     string    `json:"section"`
	PhoneNumber string    `json:"phone_number"`
	Message     string    `json:"message"`
	CreatedAt   time.Time `json:"created_at"`
}

type ContacttReq struct {
	ContactID   string         `json:"contact_id"`
	FullName    string         `json:"full_name"`
	Email       string         `json:"email"`
	Address     string         `json:"address"`
	Section     string         `json:"section"`
	PhoneNumber string         `json:"phone_number"`
	Message     string         `json:"message"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"deleted_at"`
}
