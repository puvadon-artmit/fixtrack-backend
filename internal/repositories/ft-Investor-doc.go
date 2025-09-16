package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"
	"strings"

	"gorm.io/gorm"
)

type InvestorDocRepositoryDB struct {
	db *gorm.DB
}

func NewInvestorDocRepositoryDB(db *gorm.DB) ports.InvestorDocRepository {
	// if err := db.AutoMigrate(&domains.InvestorDoc{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return InvestorDocRepositoryDB{db: db}
}

func (r InvestorDocRepositoryDB) CreateInvestorDoc(InvestorDoc *domains.InvestorDoc) error {
	if err := r.db.Create(&InvestorDoc).Error; err != nil {
		return fmt.Errorf("error occurred while adding a InvestorDoc create : %v", err)
	}
	return nil
}

func (r InvestorDocRepositoryDB) GetAllInvestorDoc() ([]domains.InvestorDoc, error) {
	var InvestorDocs []domains.InvestorDoc
	tx := r.db.Find(&InvestorDocs)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data InvestorDoc : %v", tx.Error)
	}
	return InvestorDocs, nil
}

func (r InvestorDocRepositoryDB) GetInvestorDocsFilter(name, docType string, years []int64) ([]domains.InvestorDoc, error) {
	var InvestorDocs []domains.InvestorDoc

	query := r.db.Model(&domains.InvestorDoc{})

	if name != "" {
		names := strings.Split(name, ",")
		query = query.Where("investor_doc_name IN (?)", names)
	}
	if docType != "" {
		docTypes := strings.Split(docType, ",")
		query = query.Where("type_document IN (?)", docTypes)
	}
	if len(years) > 0 {
		query = query.Where("year IN (?)", years)
	}

	tx := query.Find(&InvestorDocs)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving InvestorDocs: %v", tx.Error)
	}

	return InvestorDocs, nil
}

func (r InvestorDocRepositoryDB) GetInvestorDocByID(investorDocID string) ([]domains.InvestorDoc, error) {
	var InvestorDocs []domains.InvestorDoc
	if err := r.db.Where("investor_doc_id = ?", investorDocID).Find(&InvestorDocs).Error; err != nil {
		return nil, err
	}
	return InvestorDocs, nil
}

func (r InvestorDocRepositoryDB) UpdateInvestorDoc(investorDocID string, updatedFields map[string]interface{}) error {
	var Content domains.InvestorDoc
	if err := r.db.First(&Content, "investor_doc_id = ?", investorDocID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r InvestorDocRepositoryDB) DeleteInvestorDoc(InvestorDocID string) error {
	var Content domains.InvestorDoc
	if err := r.db.First(&Content, "investor_doc_id = ?", InvestorDocID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
