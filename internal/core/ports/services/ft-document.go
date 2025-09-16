package ports

import (
	"backend/internal/core/models"
	"io"
)

type DocumentService interface {
	CreateDocumentService(req models.DocumentResp) error
	GetAllDocumentservice() ([]models.DocumenttReq, error)
	UploadSignedUrlDocument(fileName string, file io.Reader) (string, error)
	GetDocumentByTypeDocumentService(typeDocument string) ([]models.DocumenttReq, error)
	GetAllDocumentAdminService() ([]models.DocumentAdminReq, error)
	GetDocumentAdminByIDService(documentID string) ([]models.DocumentAdminReq, error)
	UpdateDocumentService(documentID string, updatedFields map[string]interface{}) error
	DeleteOldImage(imageURL string) error
	DeleteDocumentService(documentID string) error
}
