package ports

import (
	"backend/internal/core/models"
	"io"
)

type MilestoneService interface {
	CreateMilestoneService(req models.MilestoneResp) error
	GetAllService() ([]models.MilestoneReq, error)
	GetAllAdminService() ([]models.MilestoneAdminReq, error)
	UploadSignedUrlMilestoneImage(fileName string, file io.Reader) (string, error)
	DeleteOldImage(imageURL string) error
	DeleteMilestone(milestoneID string) error
	UpdateMilestoneervice(MilestoneID string, updatedFields map[string]interface{}) error
	GetMilestoneByIDService(milestoneID string) ([]models.MilestoneAdminReq, error)
}
