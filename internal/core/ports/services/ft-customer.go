package ports

import "backend/internal/core/models"

type CustomerService interface {
	CreateCustomerService(req models.CustomerResp) error
	SignIn(dto models.LoginResp) (string, error)
	GetProfileByID(customerID string) (models.CustomerReq, error)
	GetAllCustomer() ([]models.CustomerReqAll, error)
	UpdateCustomerWithMapService(CustomerID string, updates map[string]interface{}) error
	GetCustomerByID(customerID string) (models.CustomerReq, error)
}
