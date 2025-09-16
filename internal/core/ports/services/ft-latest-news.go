package ports

import (
	"backend/internal/core/models"
	"io"
)

type LatestNewsService interface {
	CreateLatestNewsService(req models.LatestNewsResp) error
	GetAllLatestNewsservice() ([]models.LatestNewstReq, error)
	UploadSignedUrlLatestNewsImage(fileName string, file io.Reader) (string, error)
	GetAllLatestNewAdminService() ([]models.LatestNewstAdminReq, error)
	GetLatestNewByIDService(latestNewsID string) ([]models.LatestNewstAdminReq, error)
	UpdateLatestNewService(latestNewsID string, updatedFields map[string]interface{}) error
	DeleteOldImage(imageURL string) error
	DeleteLatestNewsService(LatestNewsID string) error
}
