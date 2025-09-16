package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	repositorieports "backend/internal/core/ports/repositories"
	serviceports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ComplaintService struct {
	complaintRepo repositorieports.ComplaintRepository
}

func NewComplaintService(complaintRepo repositorieports.ComplaintRepository) serviceports.ComplaintService {
	if complaintRepo == nil {
		logs.Error("ComplaintRepo is nil")
		return nil
	}
	return &ComplaintService{
		complaintRepo: complaintRepo,
	}
}

func (s *ComplaintService) CreateComplaintService(req models.ComplaintResp) error {
	if s.complaintRepo == nil {
		logs.Error("ComplaintRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Complaint ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainComplaint := domains.Complaint{
		ComplaintID:      newID.String(),
		FullName:         req.FullName,
		Email:            req.Email,
		Phone:            req.Phone,
		ComplaintTopic:   req.ComplaintTopic,
		ComplaintDetail:  req.ComplaintDetail,
		FileUpload:       req.FileUpload,
		Status:           req.Status,
		ComplaintConsent: req.ComplaintConsent,
		CreatedAt:        req.CreatedAt,
	}

	err := s.complaintRepo.CreateComplaint(&domainComplaint)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง CreateComplaint ได้: %w", err)
	}

	return nil
}

func (s *ComplaintService) GetAllComplaintService() ([]models.ComplaintReq, error) {
	domainComplaints, err := s.complaintRepo.GetAllComplaint()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Complaint ทั้งหมดได้")
	}
	var ComplaintRequests []models.ComplaintReq
	for _, domainComplaint := range domainComplaints {
		ComplaintRequest := models.ComplaintReq{
			FullName:         domainComplaint.FullName,
			Email:            domainComplaint.Email,
			Phone:            domainComplaint.Phone,
			ComplaintTopic:   domainComplaint.ComplaintTopic,
			ComplaintDetail:  domainComplaint.ComplaintDetail,
			FileUpload:       domainComplaint.FileUpload,
			ComplaintConsent: domainComplaint.ComplaintConsent,
			Status:           domainComplaint.Status,
			CreatedAt:        domainComplaint.CreatedAt,
		}
		ComplaintRequests = append(ComplaintRequests, ComplaintRequest)
	}
	return ComplaintRequests, nil
}
