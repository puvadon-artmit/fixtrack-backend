package models

import (
	"time"

	"gorm.io/gorm"
)

type EmailAlertResp struct {
	EmailAlertID string    `json:"email_alert_id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	Country      string    `json:"country"`
	Occupation   string    `json:"occupation"`
	JobPosition  string    `json:"job_position"`
	Industry     string    `json:"industry"`
	CreatedAt    time.Time `json:"created_at"`
}

type EmailAlertReq struct {
	EmailAlertID string         `json:"email_alert_id"`
	FullName     string         `json:"full_name"`
	Email        string         `json:"email"`
	Country      string         `json:"country"`
	Occupation   string         `json:"occupation"`
	JobPosition  string         `json:"job_position"`
	Industry     string         `json:"industry"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}
