package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	repositorieports "backend/internal/core/ports/repositories"
	serviceports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type JobPositionService struct {
	JobPositionRepo repositorieports.JobPositionRepository
}

func NewJobPositionService(JobPositionRepo repositorieports.JobPositionRepository) serviceports.JobPositionService {
	if JobPositionRepo == nil {
		return nil
	}
	return &JobPositionService{
		JobPositionRepo: JobPositionRepo,
	}
}

func (s *JobPositionService) CreateJobPositionService(req models.JobPositionResp) error {
	if s.JobPositionRepo == nil {
		logs.Error("JobPositionRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ JobPosition ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	JobPosition := domains.JobPosition{
		JobPositionID: newID.String(),
		JobPosition:   req.JobPosition,
		Location:      req.Location,
		Description:   req.Description,
		Panel:         req.Panel,
		Status:        "activate",
	}

	err := s.JobPositionRepo.CreateJobPosition(&JobPosition)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง JobPosition ได้: %w", err)
	}

	return nil
}

func (s *JobPositionService) GetAllJobPositionservice() ([]models.JobPositionReq, error) {
	domainJobPositions, err := s.JobPositionRepo.GetAllJobPosition()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล JobPosition ทั้งหมดได้")
	}

	var JobPositionRequests []models.JobPositionReq
	for _, domainJobPosition := range domainJobPositions {
		if domainJobPosition.Status == "disable" {
			continue
		}
		JobPositionRequest := models.JobPositionReq{
			JobPosition: domainJobPosition.JobPosition,
			Location:    domainJobPosition.Location,
			Description: domainJobPosition.Description,
			Panel:       domainJobPosition.Panel,
			Status:      domainJobPosition.Status,
		}
		JobPositionRequests = append(JobPositionRequests, JobPositionRequest)
	}

	return JobPositionRequests, nil
}

func (s *JobPositionService) GetAllJobPositionAdminService() ([]models.JobPositionReq, error) {
	domainJobPositions, err := s.JobPositionRepo.GetAllJobPosition()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล JobPosition ทั้งหมดได้")
	}

	var JobPositionRequests []models.JobPositionReq
	for _, domainJobPosition := range domainJobPositions {
		JobPositionRequest := models.JobPositionReq{
			JobPositionID: domainJobPosition.JobPositionID,
			JobPosition:   domainJobPosition.JobPosition,
			Location:      domainJobPosition.Location,
			Description:   domainJobPosition.Description,
			Panel:         domainJobPosition.Panel,
			Status:        domainJobPosition.Status,
		}
		JobPositionRequests = append(JobPositionRequests, JobPositionRequest)
	}

	return JobPositionRequests, nil
}

func (s *JobPositionService) GetJobPositionByIDService(jobPositionID string) ([]models.JobPositionReq, error) {
	domainJobPositions, err := s.JobPositionRepo.GetJobPositionByID(jobPositionID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล JobPosition ได้")
	}

	var jobPositionRequests []models.JobPositionReq
	for _, domainJobPosition := range domainJobPositions {
		jobPositionRequest := models.JobPositionReq{
			JobPositionID: domainJobPosition.JobPositionID,
			JobPosition:   domainJobPosition.JobPosition,
			Location:      domainJobPosition.Location,
			Description:   domainJobPosition.Description,
			Panel:         domainJobPosition.Panel,
			Status:        domainJobPosition.Status,
		}
		jobPositionRequests = append(jobPositionRequests, jobPositionRequest)
	}

	return jobPositionRequests, nil
}

func (s *JobPositionService) UpdateJobPositionService(jobPositionID string, updatedFields map[string]interface{}) error {
	return s.JobPositionRepo.UpdateJobPosition(jobPositionID, updatedFields)
}

func (s *JobPositionService) DeleteJobPositionService(jobPositionID string) error {
	if jobPositionID == "" {
		return errors.New("jobPositionID is required")
	}
	if _, err := uuid.Parse(jobPositionID); err != nil {
		return errors.New("invalid jobPositionID format")
	}

	if err := s.JobPositionRepo.DeleteJobPosition(jobPositionID); err != nil {
		logs.Error("JobPositionService.DeleteJobPosition: error deleting JobPosition", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete JobPosition: %w", err)
	}

	return nil
}
