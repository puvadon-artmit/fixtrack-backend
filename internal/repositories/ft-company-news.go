package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type CompanyNewsRepositoryDB struct {
	db *gorm.DB
}

func NewCompanyNewsRepositoryDB(db *gorm.DB) ports.CompanyNewsRepository {
	// if err := db.AutoMigrate(&domains.CompanyNews{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }
	return CompanyNewsRepositoryDB{db: db}
}

func (r CompanyNewsRepositoryDB) CreateCompanyNews(CompanyNews *domains.CompanyNews) error {
	return r.db.Create(&CompanyNews).Error
}

func (r CompanyNewsRepositoryDB) GetAllCompanyNews() ([]domains.CompanyNews, error) {
	isr := []domains.CompanyNews{}
	tx := r.db.Find(&isr)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return isr, nil
}

func (r CompanyNewsRepositoryDB) GetCompanyNewsByType(CompanyNewsType string, page int) ([]domains.CompanyNews, error) {
	var CompanyNews []domains.CompanyNews
	limit := 6
	offset := (page - 1) * limit
	tx := r.db.Where("company_news_type = ?", CompanyNewsType).Limit(limit).Offset(offset).Find(&CompanyNews)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return CompanyNews, nil
}

func (r CompanyNewsRepositoryDB) GetCompanyNewsByTypeName(CompanyNewsType string) ([]domains.CompanyNews, error) {
	var CompanyNews []domains.CompanyNews
	tx := r.db.Where("company_news_type = ?", CompanyNewsType).Find(&CompanyNews)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return CompanyNews, nil
}

func (r CompanyNewsRepositoryDB) GetCompanyNewsByName(CompanyNewsName string) ([]domains.CompanyNews, error) {
	var CompanyNews []domains.CompanyNews
	tx := r.db.Where("company_news_name = ?", CompanyNewsName).Find(&CompanyNews)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return CompanyNews, nil
}

func (r CompanyNewsRepositoryDB) GetCompanyNewsByNameAndType(CompanyNewsName string, CompanyNewsType string) ([]domains.CompanyNews, error) {
	var CompanyNews []domains.CompanyNews
	tx := r.db.Where("company_news_name = ? AND company_news_type = ?", CompanyNewsName, CompanyNewsType).Find(&CompanyNews)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return CompanyNews, nil
}

func (r CompanyNewsRepositoryDB) CountCompanyNewsByType(CompanyNewsType string) (int64, error) {
	var count int64
	tx := r.db.Model(&domains.CompanyNews{}).Where("company_news_type = ?", CompanyNewsType).Count(&count)
	if tx.Error != nil {
		return 0, tx.Error
	}
	return count, nil
}

func (r CompanyNewsRepositoryDB) UpdateCompanyNews(CompanyNewsID string, updatedFields map[string]interface{}) error {
	var CompanyNews domains.CompanyNews
	if err := r.db.First(&CompanyNews, "company_news_id = ?", CompanyNewsID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&CompanyNews).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r CompanyNewsRepositoryDB) GetCompanyNewsByID(CompanyNewsID string) (*domains.CompanyNews, error) {
	var CompanyNews domains.CompanyNews

	tx := r.db.Preload("Contents").First(&CompanyNews, "company_news_id = ?", CompanyNewsID)

	if tx.Error != nil {
		if tx.Error == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("CompanyNews with ID %s not found", CompanyNewsID)
		}
		return nil, tx.Error
	}

	return &CompanyNews, nil
}
