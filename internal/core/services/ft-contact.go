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

type ContactService struct {
	ContactRepo repositorieports.ContactRepository
}

func NewContactService(ContactRepo repositorieports.ContactRepository) serviceports.ContactService {
	if ContactRepo == nil {
		return nil
	}
	return &ContactService{
		ContactRepo: ContactRepo,
	}
}

func (s *ContactService) CreateContactService(req models.ContactResp) error {
	if s.ContactRepo == nil {
		logs.Error("ContactRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Contact ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	Contact := domains.Contact{
		ContactID:   newID.String(),
		FullName:    req.FullName,
		Email:       req.Email,
		Address:     req.Address,
		Section:     req.Section,
		PhoneNumber: req.PhoneNumber,
		Message:     req.Message,
	}

	err := s.ContactRepo.CreateContact(&Contact)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Contact ได้: %w", err)
	}

	return nil
}

func (s *ContactService) GetAllContactservice() ([]models.ContacttReq, error) {
	domainContacts, err := s.ContactRepo.GetAllContact()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล contact ทั้งหมดได้")
	}

	var ContactRequests []models.ContacttReq
	for _, domainContact := range domainContacts {
		ContactRequest := models.ContacttReq{
			ContactID:   domainContact.ContactID,
			FullName:    domainContact.FullName,
			Email:       domainContact.Email,
			Address:     domainContact.Address,
			PhoneNumber: domainContact.PhoneNumber,
			Section:     domainContact.Section,
			Message:     domainContact.Message,
		}
		ContactRequests = append(ContactRequests, ContactRequest)
	}

	return ContactRequests, nil
}
