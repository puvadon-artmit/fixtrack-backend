package models

import "time"

type CompanyVideoResp struct {
	CompanyVideoID   string `json:"company_video_id"`
	CompanyVideoName string `json:"company_video_name"`
	CoverVideo       string `json:"cover_video"`
	CompanyVideoType string `json:"company_video_type"`
	VideoLink        string `json:"video_link"`
	CreatedAt        string `json:"created_at"`
	Status           string `json:"status"`
}

type CompanyVideoReq struct {
	CompanyVideoID   string `json:"company_video_id"`
	CompanyVideoName string `json:"company_video_name"`
	CoverVideo       string `json:"cover_video"`
	CompanyVideoType string `json:"company_video_type"`
	VideoLink        string `json:"video_link"`
	CreatedAt        string `json:"created_at"`
	Status           string `json:"status"`
}

type CompanyVideoAdminReq struct {
	CompanyVideoID   string    `json:"company_video_id"`
	CompanyVideoName string    `json:"company_video_name"`
	CoverVideo       string    `json:"cover_video"`
	CompanyVideoType string    `json:"company_video_type"`
	VideoLink        string    `json:"video_link"`
	CreatedAt        time.Time `json:"created_at"`
	Status           string    `json:"status"`
}
