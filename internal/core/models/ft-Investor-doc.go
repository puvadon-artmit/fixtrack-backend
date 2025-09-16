package models

import (
	"time"

	"gorm.io/gorm"
)

type InvestorDocResp struct {
	InvestorDocID   string         `gorm:"type:uuid;primaryKey" json:"investor_doc_id"`
	InvestorDocName string         `json:"investor_doc_name"`
	DocumentLink    string         `json:"document_link"`
	TypeDocument    string         `json:"type_document"`
	Year            int64          `json:"year"`
	Status          string         `json:"status"`
	FileSize        string         `json:"file_size"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at,omitempty"`
}

type InvestorDocReq struct {
	InvestorDocID   string         `json:"investor_doc_id"`
	InvestorDocName string         `json:"investor_doc_name"`
	DocumentLink    string         `json:"document_link"`
	TypeDocument    string         `json:"type_document"`
	FileSize        string         `json:"file_size"`
	Year            int64          `json:"year"`
	Status          string         `json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at,omitempty"`
}
