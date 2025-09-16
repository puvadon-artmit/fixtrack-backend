package models

import (
	"time"
)

type CalendarResp struct {
	CalendarID string    `json:"calendar_id"`
	PlanName   string    `json:"plan_name"`
	PlanDetail string    `json:"plan_detail"`
	Date       string    `json:"date"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type CalendarReq struct {
	PlanName   string `json:"plan_name"`
	PlanDetail string `json:"plan_detail"`
	Date       string `json:"date"`
	Status     string `json:"status"`
	CreatedAt  string `json:"created_at"`
}

type CalendarAdminReq struct {
	CalendarID string    `json:"calendar_id"`
	PlanName   string    `json:"plan_name"`
	PlanDetail string    `json:"plan_detail"`
	Date       string    `json:"date"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
