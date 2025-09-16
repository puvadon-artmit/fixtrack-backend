package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type ComplaintRepositoryDB struct {
	db *gorm.DB
}

func NewComplaintRepositoryDB(db *gorm.DB) ports.ComplaintRepository {
	// if err := db.AutoMigrate(&domains.Complaint{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return ComplaintRepositoryDB{db: db}
}

func (r ComplaintRepositoryDB) CreateComplaint(Complaint *domains.Complaint) error {
	if err := r.db.Create(&Complaint).Error; err != nil {
		return fmt.Errorf("error occurred while adding a Complaint create : %v", err)
	}
	return nil
}

func (r ComplaintRepositoryDB) GetAllComplaint() ([]domains.Complaint, error) {
	var Complaints []domains.Complaint
	tx := r.db.Find(&Complaints)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data Complaint : %v", tx.Error)
	}
	return Complaints, nil
}
