package repositories

import (
	"backend/internal/core/domains"
	ports "backend/internal/core/ports/repositories"
	"fmt"

	"gorm.io/gorm"
)

type CustomerRepositoryDB struct {
	db *gorm.DB
}

func NewCustomerRepositoryDB(db *gorm.DB) ports.CustomerRepository {
	// if err := db.AutoMigrate(&domains.Customer{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }
	return &CustomerRepositoryDB{db: db}
}

func (r *CustomerRepositoryDB) CreateCustomer(customer *domains.Customer) error {
	if err := r.db.Create(customer).Error; err != nil {
		fmt.Printf("CreateCustomer error: %v\n", err)
		return err
	}
	return nil
}

func (r *CustomerRepositoryDB) FindByEmail(email string) (*domains.Customer, error) {
	var customer domains.Customer

	if err := r.db.Where("email = ?", email).First(&customer).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &customer, nil
}

func (r *CustomerRepositoryDB) GetCustomerByID(customerID string) (domains.Customer, error) {
	var customer domains.Customer
	if err := r.db.Where("customer_id = ?", customerID).First(&customer).Error; err != nil {
		return domains.Customer{}, err
	}
	return customer, nil
}

func (r CustomerRepositoryDB) GetAllCustomer() ([]domains.Customer, error) {
	var reviews []domains.Customer
	return reviews, r.db.Find(&reviews).Error
}

func (r CustomerRepositoryDB) UpdateCustomerWithMap(customerID string, updates map[string]interface{}) error {
	return r.db.Model(&domains.Customer{}).
		Where("customer_id = ?", customerID).
		Updates(updates).
		Error
}
