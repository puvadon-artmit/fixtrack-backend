package models

import (
	"time"

	"gorm.io/gorm"
)

type DocumentResp struct {
	DocumentID   string    `json:"document_id"`
	DocumentName string    `json:"document_name"`
	DocumentLink string    `json:"document_link"`
	FileSize     string    `json:"file_size"`
	TypeDocument string    `json:"type_document"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type DocumenttReq struct {
	DocumentID       string         `json:"document_id"`
	DocumentName     string         `json:"document_name"`
	DocumentLink     string         `json:"document_link"`
	DocumentDownload string         `json:"document_download"`
	FileSize         string         `json:"file_size"`
	TypeDocument     string         `json:"type_document"`
	Status           string         `json:"status"`
	CreatedAt        string         `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `json:"deleted_at"`
}

type DocumentAdminReq struct {
	DocumentID   string         `json:"document_id"`
	DocumentName string         `json:"document_name"`
	DocumentLink string         `json:"document_link"`
	FileSize     string         `json:"file_size"`
	TypeDocument string         `json:"type_document"`
	Status       string         `json:"status"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `json:"deleted_at"`
}
