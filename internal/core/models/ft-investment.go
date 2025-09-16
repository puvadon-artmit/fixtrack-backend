package models

import (
	"time"

	"gorm.io/gorm"
)

type InvestmentResp struct {
	InvestmentID   string         `gorm:"type:uuid;primaryKey" json:"Investment_id"`
	OpenPrice      float64        `json:"open_price"`
	HighPrice      float64        `json:"high_price"`
	LowPrice       float64        `json:"low_price"`
	ClosePrice     float64        `json:"close_price"`
	TradeVolume    int64          `json:"trade_volume"`
	TradeValue     int64          `json:"trade_value"`
	DateInvestment string         `json:"date_investment"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty"`
}

type InvestmentReq struct {
	OpenPrice      float64        `json:"open_price"`
	HighPrice      float64        `json:"high_price"`
	LowPrice       float64        `json:"low_price"`
	ClosePrice     float64        `json:"close_price"`
	TradeVolume    int64          `json:"trade_volume"`
	TradeValue     int64          `json:"trade_value"`
	DateInvestment string         `json:"date_investment"`
	Status         string         `json:"status"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `json:"deleted_at,omitempty"`
}
