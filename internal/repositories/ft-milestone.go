package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"
	"log"

	"gorm.io/gorm"
)

type MilestoneRepositoryDB struct {
	db *gorm.DB
}

func NewMilestoneRepositoryDB(db *gorm.DB) ports.MilestoneRepository {
	if err := db.AutoMigrate(&domains.Milestone{}); err != nil {
		log.Fatalf("Unable to perform auto migrate : %v", err)
	}
	return MilestoneRepositoryDB{db: db}
}

func (r MilestoneRepositoryDB) CreateMilestone(milestone *domains.Milestone) error {
	if err := r.db.Create(&milestone).Error; err != nil {
		return fmt.Errorf("error occurred while adding a milestone create : %v", err)
	}
	return nil
}

func (r MilestoneRepositoryDB) GetAllMilestone() ([]domains.Milestone, error) {
	var milestones []domains.Milestone
	tx := r.db.Find(&milestones)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data milestone : %v", tx.Error)
	}
	return milestones, nil
}

func (r MilestoneRepositoryDB) GetMilestoneByID(milestoneID string) ([]domains.Milestone, error) {
	var jobPositions []domains.Milestone
	if err := r.db.Where("milestone_id = ?", milestoneID).Find(&jobPositions).Error; err != nil {
		return nil, err
	}
	return jobPositions, nil
}

func (r MilestoneRepositoryDB) UpdateMilestone(milestoneID string, updatedFields map[string]interface{}) error {
	var Content domains.Milestone
	if err := r.db.First(&Content, "milestone_id = ?", milestoneID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r MilestoneRepositoryDB) DeleteMilestone(milestoneID string) error {
	var Content domains.Milestone
	if err := r.db.First(&Content, "milestone_id = ?", milestoneID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
