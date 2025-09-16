package domains

import (
	"time"

	"gorm.io/gorm"
)

type Customer struct {
	CustomerID string         `gorm:"type:uuid;primaryKey" json:"customer_id"`
	Firstname  string         `json:"firstname"`
	Lastname   string         `json:"lastname"`
	Email      string         `json:"email"`
	Password   string         `json:"password"`
	Status     string         `json:"status"`
	CreatedAt  *time.Time     `json:"created_at"`
	UpdatedAt  *time.Time     `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index"`
}
