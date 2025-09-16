package ports

import "backend/internal/core/domains"

type EmailAlertRepository interface {
	CreateEmailAlert(EmailAlert *domains.EmailAlert) error
	GetAllEmailAlert() ([]domains.EmailAlert, error)
}
