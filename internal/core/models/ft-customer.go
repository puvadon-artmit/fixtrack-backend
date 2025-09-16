package models

import (
	"time"

	"gorm.io/gorm"
)

type CustomerResp struct {
	CustomerID string         `json:"customer_id"`
	Firstname  string         `json:"firstname"`
	Lastname   string         `json:"lastname"`
	Email      string         `json:"email"`
	Password   string         `json:"password"`
	Status     string         `json:"status"`
	CreatedAt  *time.Time     `json:"created_at"`
	UpdatedAt  *time.Time     `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"-"`
}

type CustomerReq struct {
	Firstname string `json:"firstname"`
	Lastname  string `json:"lastname"`
	Email     string `json:"email"`
	Password  string `json:"password"`
}

type CustomerReqAll struct {
	CustomerID string `json:"customer_id"`
	Firstname  string `json:"firstname"`
	Lastname   string `json:"lastname"`
	Email      string `json:"email"`
}
