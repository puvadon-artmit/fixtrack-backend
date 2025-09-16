package ports

import "backend/internal/core/models"

type JobPositionService interface {
	CreateJobPositionService(req models.JobPositionResp) error
	GetAllJobPositionservice() ([]models.JobPositionReq, error)
	GetAllJobPositionAdminService() ([]models.JobPositionReq, error)
	GetJobPositionByIDService(jobPositionID string) ([]models.JobPositionReq, error)
	UpdateJobPositionService(jobPositionID string, updatedFields map[string]interface{}) error
	DeleteJobPositionService(jobPositionID string) error
}
