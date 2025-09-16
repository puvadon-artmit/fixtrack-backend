package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type DocumentRepositoryDB struct {
	db *gorm.DB
}

func NewDocumentRepositoryDB(db *gorm.DB) ports.DocumentRepository {
	// if err := db.AutoMigrate(&domains.Document{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return DocumentRepositoryDB{db: db}
}

func (r DocumentRepositoryDB) CreateDocument(Document *domains.Document) error {
	return r.db.Create(Document).Error
}

func (r DocumentRepositoryDB) GetAllDocument() ([]domains.Document, error) {
	var Document []domains.Document
	tx := r.db.Find(&Document)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return Document, nil
}

func (r DocumentRepositoryDB) GetDocumentByTypeDocument(typeDocument string) ([]domains.Document, error) {
	var Document []domains.Document
	tx := r.db.Where("type_document = ?", typeDocument).Find(&Document)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving document by type_document: %v", tx.Error)
	}
	return Document, nil
}

func (r DocumentRepositoryDB) GetDocumentByID(documentID string) ([]domains.Document, error) {
	var Content []domains.Document
	tx := r.db.Where("document_id = ?", documentID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by document_id: %v", tx.Error)
	}
	return Content, nil
}

func (r DocumentRepositoryDB) UpdateDocument(documentID string, updatedFields map[string]interface{}) error {
	var Content domains.Document
	if err := r.db.First(&Content, "document_id = ?", documentID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r DocumentRepositoryDB) DeleteDocument(documentID string) error {
	var Content domains.Document
	if err := r.db.First(&Content, "document_id = ?", documentID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
