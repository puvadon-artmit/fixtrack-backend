package models

import (
	"time"

	"gorm.io/gorm"
)

type RepairStatus string

const (
	StatusPending      RepairStatus = "pending"
	StatusInProgress   RepairStatus = "in_progress"
	StatusWaitingParts RepairStatus = "waiting_parts"
	StatusCompleted    RepairStatus = "completed"
	StatusRejected     RepairStatus = "rejected"
)

// RepairRequest = การแจ้งซ่อมหลัก
type RepairRequestResp struct {
	RequestID     string         `json:"request_id"`
	CustomerID    string         `json:"customer_id"`
	Customer      string         `json:"customer"`
	Title         string         `json:"title"`
	Description   string         `json:"description"`
	CurrentStatus RepairStatus   `json:"current_status"`
	Priority      string         `json:"priority"` // low/medium/high
	EstimatedAt   *time.Time     `json:"estimated_at,omitempty"`
	CreatedAt     *time.Time     `json:"created_at"`
	UpdatedAt     *time.Time     `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-"`

	// ความสัมพันธ์
	StatusHistory []StatusChangeResp `json:"status_history,omitempty"`
	Attachments   []AttachmentResp   `json:"attachments,omitempty"`
}

type RepairRequestReq struct {
	CustomerID  string `json:"customer_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

// ประวัติการเปลี่ยนสถานะ
type StatusChangeResp struct {
	ID              string       `json:"id"`
	RepairRequestID string       `json:"repair_request_id"`
	FromStatus      RepairStatus `json:"from_status"`
	ToStatus        RepairStatus `json:"to_status"`
	ChangedAt       time.Time    `json:"changed_at"`
	Note            string       `json:"note,omitempty"`
}

type StatusChangeReq struct {
	RepairRequestID string       `json:"repair_request_id"`
	FromStatus      RepairStatus `json:"from_status"`
	ToStatus        RepairStatus `json:"to_status"`
	Note            string       `json:"note,omitempty"`
}

// เก็บไฟล์รูป/เอกสาร
type AttachmentResp struct {
	ID              string         `json:"id"`
	RepairRequestID string         `json:"repair_request_id"`
	FileName        string         `json:"file_name"`
	ContentType     string         `json:"content_type"`
	ObjectKey       string         `json:"object_key"` // path ใน S3 / MinIO
	Size            int64          `json:"size"`
	Stage           string         `json:"stage"`
	CreatedAt       *time.Time     `json:"created_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

type AttachmentReq struct {
	RepairRequestID string `json:"repair_request_id"`
	FileName        string `json:"file_name"`
	ContentType     string `json:"content_type"`
	ObjectKey       string `json:"object_key"`
	Size            int64  `json:"size"`
	Stage           string `json:"stage"`
}
