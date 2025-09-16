package models

import (
	"time"

	"gorm.io/gorm"
)

type BoardMeetResp struct {
	BoardMeetID     string    `json:"board_meet_id"`
	MeetingName     string    `json:"meeting_name"`
	MeetingCategory string    `json:"meeting_category"`
	DocumentLink    string    `json:"document_link"`
	FileSize        string    `json:"file_size"`
	Year            int64     `json:"year"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

type BoardMeettReq struct {
	BoardMeetID     string         `json:"board_meet_id"`
	MeetingName     string         `json:"meeting_name"`
	MeetingCategory string         `json:"meeting_category"`
	DocumentLink    string         `json:"document_link"`
	FileSize        string         `json:"file_size"`
	Year            int64          `json:"year"`
	Status          string         `json:"status"`
	CreatedAt       string         `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at"`
}

type BoardMeetAdminReq struct {
	BoardMeetID     string         `json:"board_meet_id"`
	MeetingName     string         `json:"meeting_name"`
	MeetingCategory string         `json:"meeting_category"`
	DocumentLink    string         `json:"document_link"`
	FileSize        string         `json:"file_size"`
	Year            int64          `json:"year"`
	Status          string         `json:"status"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `json:"deleted_at"`
}
