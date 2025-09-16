package models

import (
	"time"

	"gorm.io/gorm"
)

type MilestoneResp struct {
	MilestoneID    string         `json:"milestone_id"`
	Month          string         `json:"month"`
	Year           int            `json:"year"`
	Detail         string         `json:"detail"`
	MilestoneImage string         `json:"milestone_image"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty"`
}

type MilestoneReq struct {
	Month          string         `json:"month"`
	Year           int            `json:"year"`
	Detail         string         `json:"detail"`
	MilestoneImage string         `json:"milestone_image"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty"`
}
type MilestoneAdminReq struct {
	MilestoneID    string         `json:"milestone_id"`
	Month          string         `json:"month"`
	Year           int            `json:"year"`
	Detail         string         `json:"detail"`
	MilestoneImage string         `json:"milestone_image"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty"`
}
