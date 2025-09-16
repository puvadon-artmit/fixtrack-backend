package ports

import "backend/internal/core/domains"

type InvestmentRepository interface {
	CreateInvestment(Investment *domains.Investment) error
	GetAllInvestment() ([]domains.Investment, error)
	GetInvestmentsByDateRange(startDate, endDate string) ([]domains.Investment, error)
}
