package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type BoardMeetRepositoryDB struct {
	db *gorm.DB
}

func NewBoardMeetRepositoryDB(db *gorm.DB) ports.BoardMeetRepository {
	// if err := db.AutoMigrate(&domains.BoardMeet{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return BoardMeetRepositoryDB{db: db}
}

func (r BoardMeetRepositoryDB) CreateBoardMeet(BoardMeet *domains.BoardMeet) error {
	return r.db.Create(BoardMeet).Error
}

func (r BoardMeetRepositoryDB) GetAllBoardMeet() ([]domains.BoardMeet, error) {
	var BoardMeet []domains.BoardMeet
	tx := r.db.Find(&BoardMeet)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy BoardMeet : %v", tx.Error)
	}
	return BoardMeet, nil
}

func (r BoardMeetRepositoryDB) GetBoardMeetByTypeBoardMeet(typeBoardMeet string) ([]domains.BoardMeet, error) {
	var BoardMeet []domains.BoardMeet
	tx := r.db.Where("type_board_meet = ?", typeBoardMeet).Find(&BoardMeet)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving BoardMeet by type_BoardMeet: %v", tx.Error)
	}
	return BoardMeet, nil
}

func (r BoardMeetRepositoryDB) GetBoardMeetByID(boardMeetID string) ([]domains.BoardMeet, error) {
	var Content []domains.BoardMeet
	tx := r.db.Where("board_meet_id = ?", boardMeetID).Find(&Content)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving  by board_meet_id: %v", tx.Error)
	}
	return Content, nil
}

func (r BoardMeetRepositoryDB) UpdateBoardMeet(boardMeetID string, updatedFields map[string]interface{}) error {
	var Content domains.BoardMeet
	if err := r.db.First(&Content, "board_meet_id = ?", boardMeetID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r BoardMeetRepositoryDB) DeleteBoardMeet(boardMeetID string) error {
	var Content domains.BoardMeet
	if err := r.db.First(&Content, "board_meet_id = ?", boardMeetID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
