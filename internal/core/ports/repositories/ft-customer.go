package ports

import "backend/internal/core/domains"

type CustomerRepository interface {
	CreateCustomer(customer *domains.Customer) error
	FindByEmail(email string) (*domains.Customer, error)
	GetCustomerByID(customerID string) (domains.Customer, error)
	GetAllCustomer() ([]domains.Customer, error)
	UpdateCustomerWithMap(customerID string, updates map[string]interface{}) error
}
