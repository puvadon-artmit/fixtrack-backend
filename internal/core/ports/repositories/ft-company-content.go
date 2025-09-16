package ports

import "backend/internal/core/domains"

type CompanyContentRepository interface {
	CreateCompanyContent(CompanyContent *domains.CompanyContent) error
	GetAllCompanyContent() ([]domains.CompanyContent, error)
	DeleteContentImage(contentImageID string) error
	CreateContentImage(ContentImage *domains.ContentImage) error
	GetAllContentImage() ([]domains.ContentImage, error)
	GetCompanyContentByID(companyContentID string) ([]domains.CompanyContent, error)
	GetContentImagesByCompanyContentIDs(companyContentIDs []string) ([]domains.ContentImage, error)
	GetCompanyContentByCompanyContentType(companyContentType string) ([]domains.CompanyContent, error)
	GetCompanyContentByLinkURL(companyContentName string) ([]domains.CompanyContent, error)
	UpdateCompanyContent(companyContentID string, updatedFields map[string]interface{}) error
	GetContentImagesByCompanyContentID(contentImageID string) ([]domains.ContentImage, error)
	CreateContentImageNews(ContentImage *domains.ContentImageNews) error
	GetAllContentImageNews() ([]domains.ContentImageNews, error)
	GetContentImageNewsBycontentImageNewsIDs(contentImageNewsIDs []string) ([]domains.ContentImageNews, error)
	GetContentImageNewsByContentImageNewsID(contentImageNewsID string) ([]domains.ContentImageNews, error)
	DeleteCompanyContent(CompanyContentID string) error
}
