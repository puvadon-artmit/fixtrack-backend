package models

import (
	"time"

	"gorm.io/gorm"
)

type CompanyContentResp struct {
	CompanyContentID     string             `json:"company_content_id"`
	CompanyContentName   string             `json:"company_content_name"`
	CompanyContentDetail string             `json:"company_content_detail"`
	CompanyContentImage  string             `json:"company_content_image"`
	CompanyContentType   string             `json:"company_content_type"`
	DisplayConditions    string             `json:"display_conditions"`
	Status               string             `json:"status"`
	LinkURL              string             `json:"link_url"`
	ContentImages        []ContentImageResp `json:"content_images"`
	CreatedAt            time.Time          `json:"-"`
	CreatedAtStr         string             `json:"created_at"`
	UpdatedAt            time.Time          `json:"updated_at"`
	DeletedAt            gorm.DeletedAt     `json:"deleted_at"`
}

type ContentImageResp struct {
	ContentImageID   string `json:"content_image_id"`
	CompanyContentID string `json:"company_content_id"`
	ImageURL         string `json:"image_url"`
}

type CompanyContentReq struct {
	CompanyContentID     string            `json:"company_content_id"`
	CompanyContentName   string            `json:"company_content_name"`
	CompanyContentDetail string            `json:"company_content_detail"`
	CompanyContentImage  string            `json:"company_content_image"`
	CompanyContentType   string            `json:"company_content_type"`
	DisplayConditions    string            `json:"display_conditions"`
	Status               string            `json:"status"`
	LinkURL              string            `json:"link_url"`
	CreatedAt            time.Time         `json:"created_at"`
	CreatedAtStr         string            `json:"created_at_str"`
	UpdatedAt            time.Time         `json:"updated_at"`
	DeletedAt            *time.Time        `json:"deleted_at,omitempty"`
	ContentImages        []ContentImageReq `json:"content_images"`
}

type ContentImageReq struct {
	ContentImageID   string         `json:"content_image_id"`
	CompanyContentID string         `json:"company_content_id"`
	ImageURL         string         `json:"image_url"`
	DeletedAt        gorm.DeletedAt `json:"deleted_at,omitempty"`
}

type ContentImageNewsReq struct {
	ContentImageNewsID string         `json:"content_image_news_id"`
	ImageURL           string         `json:"image_url"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `json:"deleted_at,omitempty"`
}

type ContentImageNewsResp struct {
	ContentImageNewsID string         `json:"content_image_news_id"`
	ImageURL           string         `json:"image_url"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `json:"deleted_at,omitempty"`
}
