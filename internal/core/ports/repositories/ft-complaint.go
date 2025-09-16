package ports

import "backend/internal/core/domains"

type ComplaintRepository interface {
	CreateComplaint(Complaint *domains.Complaint) error
	GetAllComplaint() ([]domains.Complaint, error)
}
