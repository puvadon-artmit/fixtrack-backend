package ports

import "backend/internal/core/domains"

type OnlineDocumentRepository interface {
	CreateOnlineDocument(OnlineDocument *domains.OnlineDocument) error
	GetAllOnlineDocument() ([]domains.OnlineDocument, error)
	GetOnlineDocumentByOnlineDocumentCategory(onlineDocumentCategory string) ([]domains.OnlineDocument, error)
	GetOnlineDocumentByOnlineDocumentName(onlineDocumentName string) ([]domains.OnlineDocument, error)
	GetOnlineDocumentByID(onlineDocumentID string) ([]domains.OnlineDocument, error)
	UpdateOnlineDocument(onlineDocumentID string, updatedFields map[string]interface{}) error
	DeleteOnlineDocument(onlineDocumentID string) error
}
