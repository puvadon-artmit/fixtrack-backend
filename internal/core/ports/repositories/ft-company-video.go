package ports

import "backend/internal/core/domains"

type CompanyVideoRepository interface {
	CreateCompanyVideo(CompanyVideo *domains.CompanyVideo) error
	GetAllCompanyVideo() ([]domains.CompanyVideo, error)
	GetCompanyVideoByCompanyVideoType(companyVideoType string) ([]domains.CompanyVideo, error)
	GetCompanyVideoByID(companyVideoID string) ([]domains.CompanyVideo, error)
	UpdateCompanyVideo(companyVideoID string, updatedFields map[string]interface{}) error
	DeleteCompanyVideo(CompanyVideoID string) error
}
