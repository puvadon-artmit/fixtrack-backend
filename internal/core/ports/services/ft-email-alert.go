package ports

import "backend/internal/core/models"

type EmailAlertService interface {
	CreateEmailAlertService(req models.EmailAlertResp) error
	GetAllEmailAlertservice() ([]models.EmailAlertReq, error)
}
