package repositories

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type CompanyContentRepositoryDB struct {
	db *gorm.DB
}

func NewCompanyContentRepositoryDB(db *gorm.DB) ports.CompanyContentRepository {
	// for _, model := range []interface{}{&domains.CompanyContent{}, &domains.ContentImage{}, &domains.ContentImageNews{}} {
	// 	if err := db.AutoMigrate(model); err != nil {
	// 		log.Fatalf("Unable to perform auto migrate: %v", err)
	// 	}
	// }
	return CompanyContentRepositoryDB{db: db}
}

func (r CompanyContentRepositoryDB) GetCompanyContentByCompanyContentType(companyContentType string) ([]domains.CompanyContent, error) {
	var Content []domains.CompanyContent
	tx := r.db.Where("company_content_type = ?", companyContentType).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving Content by company_content_type: %v", tx.Error)
	}
	return Content, nil
}

func (r CompanyContentRepositoryDB) DeleteContentImage(contentImageID string) error {
	var contentImage domains.ContentImage
	if err := r.db.First(&contentImage, "content_image_id = ?", contentImageID).Error; err != nil {
		return err
	}
	if err := r.db.Delete(&contentImage).Error; err != nil {
		return err
	}

	return nil
}

func (r CompanyContentRepositoryDB) GetCompanyContentByID(companyContentID string) ([]domains.CompanyContent, error) {
	var Content []domains.CompanyContent
	tx := r.db.Where("company_content_id = ?", companyContentID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by company_content_id: %v", tx.Error)
	}
	return Content, nil
}

func (r CompanyContentRepositoryDB) DeleteCompanyContent(CompanyContentID string) error {
	var Content domains.CompanyContent
	if err := r.db.First(&Content, "company_content_id = ?", CompanyContentID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}

func (r CompanyContentRepositoryDB) UpdateCompanyContent(companyContentID string, updatedFields map[string]interface{}) error {
	var Content domains.CompanyContent
	if err := r.db.First(&Content, "company_content_id = ?", companyContentID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	if contentImages, ok := updatedFields["ContentImages"]; ok {
		var contentImageRecords []domains.ContentImage
		for _, contentImageResp := range contentImages.([]models.ContentImageResp) {
			contentImageRecord := domains.ContentImage{
				ContentImageID:   contentImageResp.ContentImageID,
				CompanyContentID: contentImageResp.CompanyContentID,
				ImageURL:         contentImageResp.ImageURL,
			}
			contentImageRecords = append(contentImageRecords, contentImageRecord)
		}

		for _, contentImage := range contentImageRecords {
			if err := r.db.Create(&contentImage).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

func (r CompanyContentRepositoryDB) GetCompanyContentByLinkURL(companyContentName string) ([]domains.CompanyContent, error) {
	var Content []domains.CompanyContent
	tx := r.db.Where("link_url = ?", companyContentName).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving Content by link_url: %v", tx.Error)
	}
	return Content, nil
}

func (r CompanyContentRepositoryDB) CreateCompanyContent(CompanyContent *domains.CompanyContent) error {
	if err := r.db.Create(&CompanyContent).Error; err != nil {
		return fmt.Errorf("error occurred while adding a CompanyContent create : %v", err)
	}
	return nil
}

func (r CompanyContentRepositoryDB) GetAllCompanyContent() ([]domains.CompanyContent, error) {
	var CompanyContents []domains.CompanyContent
	tx := r.db.Find(&CompanyContents)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data CompanyContent : %v", tx.Error)
	}
	return CompanyContents, nil
}

func (r CompanyContentRepositoryDB) CreateContentImage(ContentImage *domains.ContentImage) error {
	if err := r.db.Create(&ContentImage).Error; err != nil {
		return fmt.Errorf("error occurred while adding a CompanyContent create : %v", err)
	}
	return nil
}

func (r CompanyContentRepositoryDB) GetAllContentImage() ([]domains.ContentImage, error) {
	var ContentImage []domains.ContentImage
	tx := r.db.Find(&ContentImage)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data CompanyContent : %v", tx.Error)
	}
	return ContentImage, nil
}

func (r CompanyContentRepositoryDB) GetContentImagesByCompanyContentIDs(companyContentIDs []string) ([]domains.ContentImage, error) {
	var contentImages []domains.ContentImage
	err := r.db.Where("company_content_id IN ?", companyContentIDs).Find(&contentImages).Error
	if err != nil {
		return nil, err
	}
	return contentImages, nil
}

func (r CompanyContentRepositoryDB) GetContentImagesByCompanyContentID(contentImageID string) ([]domains.ContentImage, error) {
	var Content []domains.ContentImage
	tx := r.db.Where("content_image_id = ?", contentImageID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by content_image_id: %v", tx.Error)
	}
	return Content, nil
}

func (r CompanyContentRepositoryDB) CreateContentImageNews(ContentImage *domains.ContentImageNews) error {
	if err := r.db.Create(&ContentImage).Error; err != nil {
		return fmt.Errorf("error occurred while adding a CompanyContent create : %v", err)
	}
	return nil
}

func (r CompanyContentRepositoryDB) GetAllContentImageNews() ([]domains.ContentImageNews, error) {
	var ContentImage []domains.ContentImageNews
	tx := r.db.Find(&ContentImage)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data CompanyContent : %v", tx.Error)
	}
	return ContentImage, nil
}

func (r CompanyContentRepositoryDB) GetContentImageNewsBycontentImageNewsIDs(contentImageNewsIDs []string) ([]domains.ContentImageNews, error) {
	var contentImages []domains.ContentImageNews
	err := r.db.Where("content_image_news_id IN ?", contentImageNewsIDs).Find(&contentImages).Error
	if err != nil {
		return nil, err
	}
	return contentImages, nil
}

func (r CompanyContentRepositoryDB) GetContentImageNewsByContentImageNewsID(contentImageNewsID string) ([]domains.ContentImageNews, error) {
	var Content []domains.ContentImageNews
	tx := r.db.Where("content_image_news_id = ?", contentImageNewsID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by content_image_news_id: %v", tx.Error)
	}
	return Content, nil
}
