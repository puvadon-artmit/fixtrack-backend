package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type JobPositionRepositoryDB struct {
	db *gorm.DB
}

func NewJobPositionRepositoryDB(db *gorm.DB) ports.JobPositionRepository {
	// if err := db.AutoMigrate(&domains.JobPosition{}); err != nil {
	// 	log.Fatalf("Unable to perform auto migrate : %v", err)
	// }
	return JobPositionRepositoryDB{db: db}
}

func (r JobPositionRepositoryDB) CreateJobPosition(JobPosition *domains.JobPosition) error {
	return r.db.Create(JobPosition).Error
}

func (r JobPositionRepositoryDB) GetAllJobPosition() ([]domains.JobPosition, error) {
	var JobPosition []domains.JobPosition
	tx := r.db.Find(&JobPosition)
	if tx.Error != nil {
		return nil, fmt.Errorf("error occurred while retrieving data policy document : %v", tx.Error)
	}
	return JobPosition, nil
}

func (r JobPositionRepositoryDB) GetJobPositionByID(jobPositionID string) ([]domains.JobPosition, error) {
	var jobPositions []domains.JobPosition
	if err := r.db.Where("job_position_id = ?", jobPositionID).Find(&jobPositions).Error; err != nil {
		return nil, err
	}
	return jobPositions, nil
}

func (r JobPositionRepositoryDB) UpdateJobPosition(jobPositionID string, updatedFields map[string]interface{}) error {
	var Content domains.JobPosition
	if err := r.db.First(&Content, "job_position_id = ?", jobPositionID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&Content).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r JobPositionRepositoryDB) DeleteJobPosition(jobPositionID string) error {
	var Content domains.JobPosition
	if err := r.db.First(&Content, "job_position_id = ?", jobPositionID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&Content).Error; err != nil {
		return err
	}

	return nil
}
