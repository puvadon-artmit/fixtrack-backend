package ports

import (
	"backend/internal/core/models"
	"io"
)

type PolicyDocumentServices interface {
	CreatePolicyDocumentService(req models.PolicyDocumentResp) error
	GetAllPolicyDocumentService() ([]models.PolicyDocumentReq, error)
	UploadSignedUrlPolicyDocument(fileName string, file io.Reader) (string, error)
	UpdatePolicyDocumentService(policyDocumentID string, updatedFields map[string]interface{}) error
	GetPolicyDocumentByIDService(policyDocumentID string) ([]models.PolicyDocumentAdminReq, error)
	GetAllPolicyDocumentAdminService() ([]models.PolicyDocumentAdminReq, error)
	DeleteOldImage(imageURL string) error
	DeletePolicyDocumentService(policyDocumentID string) error
}
