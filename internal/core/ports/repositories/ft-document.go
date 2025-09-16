package ports

import "backend/internal/core/domains"

type DocumentRepository interface {
	CreateDocument(Document *domains.Document) error
	GetAllDocument() ([]domains.Document, error)
	GetDocumentByTypeDocument(typeDocument string) ([]domains.Document, error)
	GetDocumentByID(documentID string) ([]domains.Document, error)
	UpdateDocument(documentID string, updatedFields map[string]interface{}) error
	DeleteDocument(documentID string) error
}
