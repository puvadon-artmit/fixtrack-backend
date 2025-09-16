package domains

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
type RepairRequest struct {
	RequestID     string         `gorm:"type:uuid;primaryKey" json:"request_id"`
	CustomerID    string         `gorm:"type:uuid;index" json:"customer_id"`
	Customer      *Customer      `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	Title         string         `json:"title"`
	Description   string         `gorm:"type:text" json:"description"`
	CurrentStatus RepairStatus   `gorm:"type:varchar(32);index" json:"current_status"`
	Priority      string         `json:"priority"` // low/medium/high
	EstimatedAt   *time.Time     `json:"estimated_at,omitempty"`
	CreatedAt     *time.Time     `json:"created_at"`
	UpdatedAt     *time.Time     `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`

	// ความสัมพันธ์
	StatusHistory []StatusChange `gorm:"foreignKey:RepairRequestID" json:"status_history,omitempty"`
	Attachments   []Attachment   `gorm:"foreignKey:RepairRequestID" json:"attachments,omitempty"`
}

// ประวัติการเปลี่ยนสถานะ
type StatusChange struct {
	ID              string       `gorm:"type:uuid;primaryKey" json:"id"`
	RepairRequestID string       `gorm:"type:uuid;index" json:"repair_request_id"`
	FromStatus      RepairStatus `gorm:"type:varchar(32)" json:"from_status"`
	ToStatus        RepairStatus `gorm:"type:varchar(32)" json:"to_status"`
	ChangedAt       time.Time    `json:"changed_at"`
	Note            string       `gorm:"type:text" json:"note,omitempty"`
}

// เก็บไฟล์รูป/เอกสาร
type Attachment struct {
	ID              string         `gorm:"type:uuid;primaryKey" json:"id"`
	RepairRequestID string         `gorm:"type:uuid;index" json:"repair_request_id"`
	FileName        string         `json:"file_name"`
	ContentType     string         `json:"content_type"`
	ObjectKey       string         `json:"object_key"` // path ใน S3 / MinIO
	Size            int64          `json:"size"`
	Stage           string         `json:"stage"`
	CreatedAt       *time.Time     `json:"created_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}
