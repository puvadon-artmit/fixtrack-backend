package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type LatestNewsRepositoryDB struct {
	db *gorm.DB
}

func NewLatestNewsRepositoryDB(db *gorm.DB) ports.LatestNewsRepository {
	// if err := db.AutoMigrate(&domains.LatestNews{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return LatestNewsRepositoryDB{db: db}
}

func (r LatestNewsRepositoryDB) CreateLatestNews(LatestNews *domains.LatestNews) error {
	return r.db.Create(LatestNews).Error
}

func (r LatestNewsRepositoryDB) GetAllLatestNews() ([]domains.LatestNews, error) {
	var LatestNews []domains.LatestNews
	tx := r.db.Find(&LatestNews)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data latest news : %v", tx.Error)
	}
	return LatestNews, nil
}

func (r LatestNewsRepositoryDB) GetLatestNewByID(latestNewsID string) ([]domains.LatestNews, error) {
	var LatestNewss []domains.LatestNews
	if err := r.db.Where("latest_news_id = ?", latestNewsID).Find(&LatestNewss).Error; err != nil {
		return nil, err
	}
	return LatestNewss, nil
}

func (r LatestNewsRepositoryDB) UpdateLatestNew(latestNewsID string, updatedFields map[string]interface{}) error {
	var Content domains.LatestNews
	if err := r.db.First(&Content, "latest_news_id = ?", latestNewsID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r LatestNewsRepositoryDB) DeleteLatestNews(LatestNewsID string) error {
	var Content domains.LatestNews
	if err := r.db.First(&Content, "latest_news_id = ?", LatestNewsID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
