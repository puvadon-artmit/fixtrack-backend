package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type ContactRepositoryDB struct {
	db *gorm.DB
}

func NewContactRepositoryDB(db *gorm.DB) ports.ContactRepository {
	// if err := db.AutoMigrate(&domains.Contact{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return ContactRepositoryDB{db: db}
}

func (r ContactRepositoryDB) CreateContact(Contact *domains.Contact) error {
	return r.db.Create(Contact).Error
}

func (r ContactRepositoryDB) GetAllContact() ([]domains.Contact, error) {
	var Contact []domains.Contact
	tx := r.db.Find(&Contact)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return Contact, nil
}
