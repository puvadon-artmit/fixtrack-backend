package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type CompanyVideoRepositoryDB struct {
	db *gorm.DB
}

func NewCompanyVideoRepositoryDB(db *gorm.DB) ports.CompanyVideoRepository {
	// if err := db.AutoMigrate(&domains.CompanyVideo{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return CompanyVideoRepositoryDB{db: db}
}

func (r CompanyVideoRepositoryDB) CreateCompanyVideo(CompanyVideo *domains.CompanyVideo) error {
	return r.db.Create(CompanyVideo).Error
}

func (r CompanyVideoRepositoryDB) GetAllCompanyVideo() ([]domains.CompanyVideo, error) {
	var CompanyVideo []domains.CompanyVideo
	tx := r.db.Find(&CompanyVideo)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy CompanyVideo : %v", tx.Error)
	}
	return CompanyVideo, nil
}

func (r CompanyVideoRepositoryDB) GetCompanyVideoByCompanyVideoType(companyVideoType string) ([]domains.CompanyVideo, error) {
	var CompanyVideo []domains.CompanyVideo
	tx := r.db.Where("company_video_type = ?", companyVideoType).Find(&CompanyVideo)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving CompanyVideo by type_CompanyVideo: %v", tx.Error)
	}
	return CompanyVideo, nil
}

func (r CompanyVideoRepositoryDB) GetCompanyVideoByID(companyVideoID string) ([]domains.CompanyVideo, error) {
	var Content []domains.CompanyVideo
	tx := r.db.Where("company_video_id = ?", companyVideoID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by company_video_id: %v", tx.Error)
	}
	return Content, nil
}

func (r CompanyVideoRepositoryDB) UpdateCompanyVideo(companyVideoID string, updatedFields map[string]interface{}) error {
	var Content domains.CompanyVideo
	if err := r.db.First(&Content, "company_video_id = ?", companyVideoID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r CompanyVideoRepositoryDB) DeleteCompanyVideo(CompanyVideoID string) error {
	var Content domains.CompanyVideo
	if err := r.db.First(&Content, "company_video_id = ?", CompanyVideoID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
