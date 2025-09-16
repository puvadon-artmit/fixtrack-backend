package ports

import (
	"backend/internal/core/models"
	"io"
)

type ExecutiveBoardService interface {
	CreateExecutiveBoardService(req models.ExecutiveBoardResp) error
	GetAllExecutiveBoardervice() ([]models.ExecutiveBoardtReq, error)
	UploadSignedUrlExecutiveBoardImage(fileName string, file io.Reader) (string, error)
	GetExecutiveBoardByNameService(name string) ([]models.ExecutiveBoardtReq, error)
	GetExecutiveBoardByIDService(executiveBoardID string) ([]models.ExecutiveBoardtReq, error)
	UpdateExecutiveBoardService(executiveBoardID string, updatedFields map[string]interface{}) error
	DeleteExecutiveBoardService(executiveBoardID string) error
	DeleteOldFile(File string) error
	GetAllExecutiveBoardAdminService() ([]models.ExecutiveBoardtReq, error)
}
