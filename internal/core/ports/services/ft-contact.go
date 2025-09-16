package ports

import "backend/internal/core/models"

type ContactService interface {
	CreateContactService(req models.ContactResp) error
	GetAllContactservice() ([]models.ContacttReq, error)
}
