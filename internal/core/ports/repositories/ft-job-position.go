package ports

import "backend/internal/core/domains"

type JobPositionRepository interface {
	CreateJobPosition(JobPosition *domains.JobPosition) error
	GetAllJobPosition() ([]domains.JobPosition, error)
	GetJobPositionByID(jobPositionID string) ([]domains.JobPosition, error)
	UpdateJobPosition(jobPositionID string, updatedFields map[string]interface{}) error
	DeleteJobPosition(jobPositionID string) error
}
