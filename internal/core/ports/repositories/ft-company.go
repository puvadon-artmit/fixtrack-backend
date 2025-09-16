package ports

import "backend/internal/core/domains"

type CompanyRepository interface {
	CreateCompanysBatch(CompanyList []domains.Company) error
	GetAllCompany() ([]domains.Company, error)
	GetCompanyByID(companyID string) ([]domains.Company, error)
	UpdateCompany(companyID string, updatedFields map[string]interface{}) error
}
