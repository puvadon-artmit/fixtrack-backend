package ports

import (
	"backend/internal/core/models"
	"io"
)

type InvestorDocService interface {
	CreateInvestorDocService(req models.InvestorDocResp) error
	GetAllInvestorDocService() ([]models.InvestorDocReq, error)
	GetInvestorDocsFilterService(name, docType string, years []int64) ([]models.InvestorDocReq, error)
	UploadSignedUrlInvestorDoc(fileName string, file io.Reader) (string, error)
	GetInvestorDocByIDService(investorDocID string) ([]models.InvestorDocReq, error)
	UpdateInvestorDocService(investorDocID string, updatedFields map[string]interface{}) error
	DeleteOldFile(fileURL string) error
	DeleteInvestorDocService(InvestorDocID string) error
}
