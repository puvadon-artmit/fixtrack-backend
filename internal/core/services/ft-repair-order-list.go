package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	repositorieports "backend/internal/core/ports/repositories"
	servicesports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type RepairOrderListService struct {
	Repository repositorieports.RepairOrderListRepository
}

func NewRepairOrderListService(repository repositorieports.RepairOrderListRepository) servicesports.RepairOrderListService {
	return &RepairOrderListService{Repository: repository}
}

func (s *RepairOrderListService) CreateRepairRequestService(req models.RepairRequestResp) error {
	if s.Repository == nil {
		logs.Error("Repository is nil")
		return fmt.Errorf("repository สำหรับการจัดการ RepairRequest ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	RepairRequest := domains.RepairRequest{
		RequestID:   newID.String(),
		CustomerID:  req.CustomerID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
	}

	err := s.Repository.CreateRepairRequest(&RepairRequest)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง RepairRequest ได้: %w", err)
	}

	return nil
}

func (s *RepairOrderListService) CreateStatusChangeService(req models.StatusChangeResp) error {
	if s.Repository == nil {
		logs.Error("Repository is nil")
		return fmt.Errorf("repository สำหรับการจัดการ StatusChange ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	StatusChange := domains.StatusChange{
		ID:              newID.String(),
		RepairRequestID: req.RepairRequestID,
		FromStatus:      domains.RepairStatus(req.FromStatus),
		ToStatus:        domains.RepairStatus(req.ToStatus),
		ChangedAt:       time.Now(),
		Note:            req.Note,
	}

	err := s.Repository.CreateStatusChange(&StatusChange)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง StatusChange ได้: %w", err)
	}

	return nil
}

func (s *RepairOrderListService) CreateAttachmentService(req models.AttachmentResp) error {
	if s.Repository == nil {
		logs.Error("Repository is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Attachment ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	Attachment := domains.Attachment{
		ID:              newID.String(),
		RepairRequestID: req.RepairRequestID,
		FileName:        req.FileName,
		ContentType:     req.ContentType,
		ObjectKey:       req.ObjectKey,
		Stage:           req.Stage,
		Size:            req.Size,
	}

	err := s.Repository.CreateAttachment(&Attachment)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Attachment ได้: %w", err)
	}

	return nil
}

func (s *RepairOrderListService) GetRepairRequestWithDetailsService(customerID string) (*domains.RepairRequest, error) {
	if s.Repository == nil {
		logs.Error("Repository is nil")
		return nil, fmt.Errorf("repository สำหรับการจัดการ RepairRequest ไม่ได้ถูกตั้งค่า")
	}

	repairRequest, err := s.Repository.GetRepairRequestWithDetails(customerID)
	if err != nil {
		return nil, err
	}

	if repairRequest != nil && len(repairRequest.Attachments) > 0 {
		endpoint := strings.TrimRight(viper.GetString("minio.endpoint"), "/")
		bucket := strings.Trim(viper.GetString("minio.bucket_name"), "/")
		for i := range repairRequest.Attachments {
			objKey := strings.TrimLeft(repairRequest.Attachments[i].ObjectKey, "/")
			repairRequest.Attachments[i].ObjectKey = fmt.Sprintf("https://%s/%s/%s", endpoint, bucket, objKey)
		}
	}

	return repairRequest, nil
}
