package models

import (
	"time"

	"gorm.io/gorm"
)

type LatestNewsResp struct {
	LatestNewsID string    `json:"latest_news_id"`
	NewsTitle    string    `json:"news_title"`
	NewsDocument string    `json:"news_document"`
	FileSize     string    `json:"file_size"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type LatestNewstReq struct {
	LatestNewsID string         `json:"latest_news_id"`
	NewsTitle    string         `json:"news_title"`
	NewsDocument string         `json:"news_document"`
	FileSize     string         `json:"file_size"`
	Status       string         `json:"status"`
	CreatedAt    string         `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}

type LatestNewstAdminReq struct {
	LatestNewsID string         `json:"latest_news_id"`
	NewsTitle    string         `json:"news_title"`
	NewsDocument string         `json:"news_document"`
	FileSize     string         `json:"file_size"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}
