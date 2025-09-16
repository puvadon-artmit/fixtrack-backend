package ports

import "backend/internal/core/domains"

type ContactRepository interface {
	CreateContact(Contact *domains.Contact) error
	GetAllContact() ([]domains.Contact, error)
}
