package ports

import "backend/internal/core/domains"

type InvestorDocRepository interface {
	CreateInvestorDoc(InvestorDoc *domains.InvestorDoc) error
	GetAllInvestorDoc() ([]domains.InvestorDoc, error)
	GetInvestorDocsFilter(name, docType string, years []int64) ([]domains.InvestorDoc, error)
	GetInvestorDocByID(investorDocID string) ([]domains.InvestorDoc, error)
	UpdateInvestorDoc(investorDocID string, updatedFields map[string]interface{}) error
	DeleteInvestorDoc(InvestorDocID string) error
}
