package ports

import "backend/internal/core/domains"

type CompanyNewsRepository interface {
	CreateCompanyNews(CompanyNews *domains.CompanyNews) error
	GetAllCompanyNews() ([]domains.CompanyNews, error)
	GetCompanyNewsByType(CompanyNewsType string, page int) ([]domains.CompanyNews, error)
	CountCompanyNewsByType(CompanyNewsType string) (int64, error)
	GetCompanyNewsByName(CompanyNewsName string) ([]domains.CompanyNews, error)
	UpdateCompanyNews(CompanyNewsID string, updatedFields map[string]interface{}) error
	GetCompanyNewsByID(CompanyNewsID string) (*domains.CompanyNews, error)
	GetCompanyNewsByTypeName(CompanyNewsType string) ([]domains.CompanyNews, error)
	GetCompanyNewsByNameAndType(CompanyNewsName string, CompanyNewsType string) ([]domains.CompanyNews, error)
}
