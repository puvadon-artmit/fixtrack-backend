package ports

import (
	"backend/internal/core/models"
	"io"
)

type CompanyContentService interface {
	CreateCompanyContentService(req models.CompanyContentResp) error
	GetAllCompanyContentService() ([]models.CompanyContentReq, error)
	UploadSignedUrlImage(directory string, fileName string, file io.Reader) (string, error)
	GetCompanyContentByCompanyContentTypeService(companyContentType string) ([]models.CompanyContentReq, error)
	GetCompanyContentByLinkURLService(linkURL string) ([]models.CompanyContentReq, error)
	GetCompanyContentByIDService(companyContentID string) ([]models.CompanyContentReq, error)
	UpdateCompanyContentService(companyContentID string, updatedFields map[string]interface{}) error
	DeleteOldImage(imageURL string) error
	DeleteContentImageService(contentImageID string) error
	CreateContentImageNewService(req models.ContentImageNewsResp) error
	GetAllContentImageNewService() ([]models.ContentImageNewsReq, error)
	DeleteCompanyContentService(CompanyContentID string) error
}
