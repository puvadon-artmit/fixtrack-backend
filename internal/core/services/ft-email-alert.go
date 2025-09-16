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
)

type EmailAlertService struct {
	EmailAlertRepo repositorieports.EmailAlertRepository
}

func NewEmailAlertService(EmailAlertRepo repositorieports.EmailAlertRepository) serviceports.EmailAlertService {
	if EmailAlertRepo == nil {
		return nil
	}
	return &EmailAlertService{
		EmailAlertRepo: EmailAlertRepo,
	}
}

func (s *EmailAlertService) CreateEmailAlertService(req models.EmailAlertResp) error {
	if s.EmailAlertRepo == nil {
		logs.Error("EmailAlertRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ EmailAlert ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	EmailAlert := domains.EmailAlert{
		EmailAlertID: newID.String(),
		FullName:     req.FullName,
		Email:        req.Email,
		Country:      req.Country,
		Occupation:   req.Occupation,
		Industry:     req.Industry,
		JobPosition:  req.JobPosition,
	}

	err := s.EmailAlertRepo.CreateEmailAlert(&EmailAlert)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง EmailAlert ได้: %w", err)
	}

	return nil
}

func (s *EmailAlertService) GetAllEmailAlertservice() ([]models.EmailAlertReq, error) {
	domainEmailAlerts, err := s.EmailAlertRepo.GetAllEmailAlert()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล EmailAlert ทั้งหมดได้")
	}

	var EmailAlertRequests []models.EmailAlertReq
	for _, domainEmailAlert := range domainEmailAlerts {
		EmailAlertRequest := models.EmailAlertReq{
			EmailAlertID: domainEmailAlert.EmailAlertID,
			FullName:     domainEmailAlert.FullName,
			Email:        domainEmailAlert.Email,
			Country:      domainEmailAlert.Country,
			Occupation:   domainEmailAlert.Occupation,
			JobPosition:  domainEmailAlert.JobPosition,
			Industry:     domainEmailAlert.Industry,
		}
		EmailAlertRequests = append(EmailAlertRequests, EmailAlertRequest)
	}

	return EmailAlertRequests, nil
}
