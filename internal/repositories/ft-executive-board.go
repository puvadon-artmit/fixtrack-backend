package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type ExecutiveBoardRepositoryDB struct {
	db *gorm.DB
}

func NewExecutiveBoardRepositoryDB(db *gorm.DB) ports.ExecutiveBoardRepository {
	// if err := db.AutoMigrate(&domains.ExecutiveBoard{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return ExecutiveBoardRepositoryDB{db: db}
}

func (r ExecutiveBoardRepositoryDB) CreateExecutiveBoardsBatch(ExecutiveBoardList *domains.ExecutiveBoard) error {
	return r.db.Create(&ExecutiveBoardList).Error
}

func (r ExecutiveBoardRepositoryDB) CreateExecutiveBoards(ExecutiveBoard *domains.ExecutiveBoard) error {
	return r.db.Create(ExecutiveBoard).Error
}

func (r ExecutiveBoardRepositoryDB) GetAllExecutiveBoard() ([]domains.ExecutiveBoard, error) {
	var ExecutiveBoard []domains.ExecutiveBoard
	tx := r.db.Find(&ExecutiveBoard)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data executive board : %v", tx.Error)
	}
	return ExecutiveBoard, nil
}

func (r ExecutiveBoardRepositoryDB) GetExecutiveBoardByName(name string) ([]domains.ExecutiveBoard, error) {
	var ExecutiveBoard []domains.ExecutiveBoard
	tx := r.db.Where("name_executive = ?", name).Find(&ExecutiveBoard)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving executive board by name: %v", tx.Error)
	}
	return ExecutiveBoard, nil
}

func (r ExecutiveBoardRepositoryDB) GetExecutiveBoardByID(executiveBoardID string) ([]domains.ExecutiveBoard, error) {
	var ExecutiveBoards []domains.ExecutiveBoard
	if err := r.db.Where("executive_board_id = ?", executiveBoardID).Find(&ExecutiveBoards).Error; err != nil {
		return nil, err
	}
	return ExecutiveBoards, nil
}

func (r ExecutiveBoardRepositoryDB) UpdateExecutiveBoard(executiveBoardID string, updatedFields map[string]interface{}) error {
	var Content domains.ExecutiveBoard
	if err := r.db.First(&Content, "executive_board_id = ?", executiveBoardID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r ExecutiveBoardRepositoryDB) DeleteExecutiveBoard(executiveBoardID string) error {
	var Content domains.ExecutiveBoard
	if err := r.db.First(&Content, "executive_board_id = ?", executiveBoardID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
