package ports

import "backend/internal/core/domains"

type PolicyDocumentRepository interface {
	CreatePolicyDocument(policyDocument *domains.PolicyDocuments) error
	GetAllPolicyDocument() ([]domains.PolicyDocuments, error)
	GetPolicyDocumentsByID(policyDocumentID string) ([]domains.PolicyDocuments, error)
	UpdatePolicyDocument(policyDocumentID string, updatedFields map[string]interface{}) error
	DeletePolicyDocument(policyDocumentID string) error
}
