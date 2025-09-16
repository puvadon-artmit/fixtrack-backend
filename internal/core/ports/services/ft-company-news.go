package ports

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	"io"
)

type CompanyNewservice interface {
	GetAllInsuranceCompanies() ([]models.CompanyNewsReq, error)
	CreateCompanyNews(req models.CompanyNewsResp) error
	UploadSignedUrlCompanyNewsFile(fileName string, file io.Reader) (string, error)
	GetCompanyNewsByType(CompanyNewsType string, page int) ([]models.CompanyNewsReq, error)
	CountCompanyNewsByType(CompanyNewsType string) (int64, error)
	GetCompanyNewsByNameService(name string) ([]models.CompanyNewsReq, error)
	DeleteOldImage(imageURL string) error
	GetCompanyNewsByID(CompanyNewsID string) (*domains.CompanyNews, error)
	UpdateCompanyNews(CompanyNewsID string, updatedFields map[string]interface{}) error
	GetCompanyNewsByCompanyNewsTypeService(CompanyNewsType string) ([]models.CompanyNewsReq, error)
	GetCompanyNewsConfigNames() ([]string, error)
	GetAllCompanyNewsAdmin() ([]models.CompanyNewsReq, error)
	GetCompanyNewsByNameAndTypeService(name, newsType string) ([]models.CompanyNewsReq, error)
}
