package ports

import "backend/internal/core/models"

type ComplaintService interface {
	CreateComplaintService(req models.ComplaintResp) error
	GetAllComplaintService() ([]models.ComplaintReq, error)
}
