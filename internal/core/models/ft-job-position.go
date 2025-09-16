package models

import (
	"time"

	"gorm.io/gorm"
)

type JobPositionReq struct {
	JobPositionID string         `json:"job_position_id"`
	JobPosition   string         `json:"job_position"`
	Location      string         `json:"location"`
	Description   string         `json:"description"`
	Panel         string         `json:"panel"`
	Status        string         `json:"status"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at"`
}

type JobPositionResp struct {
	JobPositionID string         `json:"job_position_id"`
	JobPosition   string         `json:"job_position"`
	Location      string         `json:"location"`
	Description   string         `json:"description"`
	Panel         string         `json:"panel"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"deleted_at"`
}
