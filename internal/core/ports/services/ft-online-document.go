package ports

import (
	"backend/internal/core/models"
	"io"
)

type OnlineDocumentService interface {
	CreateOnlineDocumentService(req models.OnlineDocumentResp) error
	GetAllOnlineDocumentservice() ([]models.OnlineDocumenttReq, error)
	UploadSignedUrlOnlineDocument(fileName string, file io.Reader) (string, error)
	GetOnlineDocumentByOnlineDocumentCategoryService(onlineDocumentCategory string) ([]models.OnlineDocumenttReq, error)
	GetOnlineDocumentByOnlineDocumentNameService(onlineDocumentName string) ([]models.OnlineDocumentTimeReq, error)
	GetOnlineDocumenAdmin() ([]models.OnlineDocumentTimeReq, error)
	UpdateOnlineDocumentService(onlineDocumentID string, updatedFields map[string]interface{}) error
	GetOnlineDocumentByIDService(onlineDocumentID string) ([]models.OnlineDocumentTimeReq, error)
	DeleteFile(fileURL string) error
	DeleteOnlineDocumentService(onlineDocumentID string) error
}
