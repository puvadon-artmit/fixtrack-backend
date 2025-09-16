package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type EmailAlertRepositoryDB struct {
	db *gorm.DB
}

func NewEmailAlertRepositoryDB(db *gorm.DB) ports.EmailAlertRepository {
	// if err := db.AutoMigrate(&domains.EmailAlert{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return EmailAlertRepositoryDB{db: db}
}

func (r EmailAlertRepositoryDB) CreateEmailAlert(EmailAlert *domains.EmailAlert) error {
	return r.db.Create(EmailAlert).Error
}

func (r EmailAlertRepositoryDB) GetAllEmailAlert() ([]domains.EmailAlert, error) {
	var EmailAlert []domains.EmailAlert
	tx := r.db.Find(&EmailAlert)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return EmailAlert, nil
}
