package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type OnlineDocumentRepositoryDB struct {
	db *gorm.DB
}

func NewOnlineDocumentRepositoryDB(db *gorm.DB) ports.OnlineDocumentRepository {
	// if err := db.AutoMigrate(&domains.OnlineDocument{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return OnlineDocumentRepositoryDB{db: db}
}

func (r OnlineDocumentRepositoryDB) CreateOnlineDocument(OnlineDocument *domains.OnlineDocument) error {
	return r.db.Create(OnlineDocument).Error
}

func (r OnlineDocumentRepositoryDB) GetAllOnlineDocument() ([]domains.OnlineDocument, error) {
	var OnlineDocument []domains.OnlineDocument
	tx := r.db.Find(&OnlineDocument)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy OnlineDocument : %v", tx.Error)
	}
	return OnlineDocument, nil
}

func (r OnlineDocumentRepositoryDB) GetOnlineDocumentByOnlineDocumentCategory(onlineDocumentCategory string) ([]domains.OnlineDocument, error) {
	var OnlineDocument []domains.OnlineDocument
	tx := r.db.Where("online_document_category = ?", onlineDocumentCategory).Find(&OnlineDocument)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving OnlineDocument by online_document_category: %v", tx.Error)
	}
	return OnlineDocument, nil
}

func (r OnlineDocumentRepositoryDB) GetOnlineDocumentByOnlineDocumentName(onlineDocumentName string) ([]domains.OnlineDocument, error) {
	var OnlineDocument []domains.OnlineDocument
	tx := r.db.Where("online_document_name = ?", onlineDocumentName).Find(&OnlineDocument)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving OnlineDocument by online_document_name: %v", tx.Error)
	}
	return OnlineDocument, nil
}

func (r OnlineDocumentRepositoryDB) GetOnlineDocumentByID(onlineDocumentID string) ([]domains.OnlineDocument, error) {
	var Content []domains.OnlineDocument
	tx := r.db.Where("online_document_id = ?", onlineDocumentID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by online_document_id: %v", tx.Error)
	}
	return Content, nil
}

func (r OnlineDocumentRepositoryDB) UpdateOnlineDocument(onlineDocumentID string, updatedFields map[string]interface{}) error {
	var Content domains.OnlineDocument
	if err := r.db.First(&Content, "online_document_id = ?", onlineDocumentID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r OnlineDocumentRepositoryDB) DeleteOnlineDocument(onlineDocumentID string) error {
	var Content domains.OnlineDocument
	if err := r.db.First(&Content, "online_document_id = ?", onlineDocumentID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
