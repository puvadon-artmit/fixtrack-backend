package ports

import "backend/internal/core/models"

type CompanyService interface {
	CreateCompanyService(reqs []models.CompanyResp) error
	GetAllCompanyservice() ([]models.CompanytReq, error)
	GetAllCompanyAdminService() ([]models.CompanytReq, error)
	UpdateCompanyService(companyID string, updatedFields map[string]interface{}) error
	GetCompanyByIDService(companyID string) ([]models.CompanytReq, error)
}
