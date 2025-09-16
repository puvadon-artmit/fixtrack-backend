package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type WhistleBlowingRepositoryDB struct {
	db *gorm.DB
}

func NewWhistleBlowingRepositoryDB(db *gorm.DB) ports.WhistleBlowingRepository {
	// if err := db.AutoMigrate(&domains.WhistleBlowing{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate for WhistleBlowings: %v", err)
	// }
	return WhistleBlowingRepositoryDB{db: db}
}

func (r WhistleBlowingRepositoryDB) GetAllWhistleBlowing() ([]domains.WhistleBlowing, error) {
	var WhistleBlowings []domains.WhistleBlowing
	tx := r.db.Find(&WhistleBlowings)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return WhistleBlowings, nil
}

func (r WhistleBlowingRepositoryDB) CreateWhistleBlowing(WhistleBlowing *domains.WhistleBlowing) error {
	if err := r.db.Create(&WhistleBlowing).Error; err != nil {
		return fmt.Errorf("error occurred while adding a policy document create : %v", err)
	}
	return nil
}
