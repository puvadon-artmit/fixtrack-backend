package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type PolicyDocumentRepositoryDB struct {
	db *gorm.DB
}

func NewPolicyDocumentRepositoryDB(db *gorm.DB) ports.PolicyDocumentRepository {
	// if err := db.AutoMigrate(&domains.PolicyDocuments{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate for PolicyDocuments: %v", err)
	// }
	return PolicyDocumentRepositoryDB{db: db}
}

func (r PolicyDocumentRepositoryDB) GetAllPolicyDocument() ([]domains.PolicyDocuments, error) {
	var policyDocuments []domains.PolicyDocuments
	tx := r.db.Find(&policyDocuments)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return policyDocuments, nil
}

func (r PolicyDocumentRepositoryDB) CreatePolicyDocument(policyDocument *domains.PolicyDocuments) error {
	if err := r.db.Create(&policyDocument).Error; err != nil {
		return fmt.Errorf("error occurred while adding a policy document create : %v", err)
	}
	return nil
}

func (r PolicyDocumentRepositoryDB) GetPolicyDocumentsByID(policyDocumentID string) ([]domains.PolicyDocuments, error) {
	var Content []domains.PolicyDocuments
	tx := r.db.Where("policy_document_id = ?", policyDocumentID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by policy_document_id: %v", tx.Error)
	}
	return Content, nil
}

func (r PolicyDocumentRepositoryDB) UpdatePolicyDocument(policyDocumentID string, updatedFields map[string]interface{}) error {
	var Content domains.PolicyDocuments
	if err := r.db.First(&Content, "policy_document_id = ?", policyDocumentID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r PolicyDocumentRepositoryDB) DeletePolicyDocument(policyDocumentID string) error {
	var Content domains.PolicyDocuments
	if err := r.db.First(&Content, "policy_document_id = ?", policyDocumentID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
