package ports

import (
	"backend/internal/core/models"
	"io"
)

type CompanyVideoService interface {
	CreateCompanyVideoService(req models.CompanyVideoResp) error
	GetAllCompanyVideoservice() ([]models.CompanyVideoReq, error)
	GetCompanyVideoByCompanyVideoTypeService(companyVideoType string) ([]models.CompanyVideoReq, error)
	UploadSignedUrlCoverVideo(fileName string, file io.Reader) (string, error)
	GetAllCompanyVideoAdminservice() ([]models.CompanyVideoAdminReq, error)
	GetCompanyVideoByIDService(companyVideoID string) ([]models.CompanyVideoAdminReq, error)
	UpdateCompanyVideoService(companyVideoID string, updatedFields map[string]interface{}) error
	UploadSignedUrlImage(directory string, fileName string, file io.Reader) (string, error)
	DeleteOldImage(imageURL string) error
	DeleteCompanyVideoService(companyVideoID string) error
}
