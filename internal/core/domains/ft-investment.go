package domains

import (
	"time"

	"gorm.io/gorm"
)

type Investment struct {
	InvestmentID   string `gorm:"type:uuid;primaryKey"`
	OpenPrice      float64
	HighPrice      float64
	LowPrice       float64
	ClosePrice     float64
	TradeVolume    int64
	TradeValue     int64
	DateInvestment string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      gorm.DeletedAt
}
