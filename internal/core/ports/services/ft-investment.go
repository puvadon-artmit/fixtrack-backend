package ports

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
)

type InvestmentService interface {
	CreateInvestmentService(req models.InvestmentResp) error
	GetAllInvestmentService() ([]models.InvestmentReq, error)
	GetInvestmentsByDateRange(startDate, endDate string, investment float64, shares int) ([]domains.Investment, map[string]interface{}, error)
}
