package models

import (
	"time"

	"gorm.io/gorm"
)

type PolicyDocumentResp struct {
	PolicyDocumentID string         `json:"policy_document_id"`
	TopicDocument    string         `json:"topic_document"`
	FileSize         string         `json:"file_size"`
	FilePath         string         `json:"file_path"`
	Status           string         `json:"status"`
	Topic            string         `json:"topic"`
	Panel            string         `json:"panel"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}

type PolicyDocumentReq struct {
	TopicDocument string         `json:"topic_document"`
	FileSize      string         `json:"file_size"`
	FilePath      string         `json:"file_path"`
	Status        string         `json:"status"`
	Topic         string         `json:"topic"`
	Panel         string         `json:"panel"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index"`
}

type PolicyDocumentAdminReq struct {
	PolicyDocumentID string         `json:"policy_document_id"`
	TopicDocument    string         `json:"topic_document"`
	FileSize         string         `json:"file_size"`
	FilePath         string         `json:"file_path"`
	Status           string         `json:"status"`
	Topic            string         `json:"topic"`
	Panel            string         `json:"panel"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index"`
}
