package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type InvestmentRepositoryDB struct {
	db *gorm.DB
}

func NewInvestmentRepositoryDB(db *gorm.DB) ports.InvestmentRepository {
	// if err := db.AutoMigrate(&domains.Investment{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return InvestmentRepositoryDB{db: db}
}

func (r InvestmentRepositoryDB) CreateInvestment(Investment *domains.Investment) error {
	if err := r.db.Create(&Investment).Error; err != nil {
		return fmt.Errorf("error occurred while adding a Investment create : %v", err)
	}
	return nil
}

func (r InvestmentRepositoryDB) GetAllInvestment() ([]domains.Investment, error) {
	var Investments []domains.Investment
	tx := r.db.Find(&Investments)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data Investment : %v", tx.Error)
	}
	return Investments, nil
}

func (r InvestmentRepositoryDB) GetInvestmentsByDateRange(startDate, endDate string) ([]domains.Investment, error) {
	var investments []domains.Investment
	tx := r.db.Where("date_investment BETWEEN ? AND ?", startDate, endDate).Find(&investments)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving investments: %v", tx.Error)
	}
	return investments, nil
}
