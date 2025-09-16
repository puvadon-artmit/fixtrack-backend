package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type CompanyRepositoryDB struct {
	db *gorm.DB
}

func NewCompanyRepositoryDB(db *gorm.DB) ports.CompanyRepository {
	// if err := db.AutoMigrate(&domains.Company{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return CompanyRepositoryDB{db: db}
}

func (r CompanyRepositoryDB) CreateCompanysBatch(CompanyList []domains.Company) error {
	if len(CompanyList) == 0 {
		return nil
	}
	return r.db.Create(&CompanyList).Error
}

func (r CompanyRepositoryDB) CreateCompanys(Company *domains.Company) error {
	return r.db.Create(Company).Error
}

func (r CompanyRepositoryDB) GetAllCompany() ([]domains.Company, error) {
	var Company []domains.Company
	tx := r.db.Find(&Company)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return Company, nil
}

func (r CompanyRepositoryDB) GetCompanyByID(companyID string) ([]domains.Company, error) {
	var Companys []domains.Company
	if err := r.db.Where("company_id = ?", companyID).Find(&Companys).Error; err != nil {
		return nil, err
	}
	return Companys, nil
}

func (r CompanyRepositoryDB) UpdateCompany(companyID string, updatedFields map[string]interface{}) error {
	var Content domains.Company
	if err := r.db.First(&Content, "company_id = ?", companyID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}
