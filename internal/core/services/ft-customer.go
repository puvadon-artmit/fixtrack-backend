package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	ports "backend/internal/core/ports/repositories"
	servicesports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"backend/internal/pkgs/utils"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type CustomerService struct {
	CustomerisrRepo ports.CustomerRepository
}

func NewCustomerService(CustomerisrRepo ports.CustomerRepository) servicesports.CustomerService {
	return &CustomerService{CustomerisrRepo: CustomerisrRepo}
}

func (s *CustomerService) CreateCustomerService(req models.CustomerResp) error {

	newID := uuid.New()

	encodedPassword := utils.Encode(req.Password)

	domainISR := domains.Customer{
		CustomerID: newID.String(),
		Firstname:  req.Firstname,
		Lastname:   req.Lastname,
		Email:      req.Email,
		Password:   encodedPassword,
		Status:     "activate",
	}

	if s.CustomerisrRepo == nil {
		log.Println("CustomerRepo is nil")
		return fmt.Errorf("Customer repository is not initialized")
	}

	err := s.CustomerisrRepo.CreateCustomer(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create Customer: %w", err)
	}

	return nil
}

func (s *CustomerService) UpdateCustomerWithMapService(CustomerID string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return fmt.Errorf("no fields to update")
	}

	if password, ok := updates["password"]; ok {
		encodedPassword := utils.Encode(password.(string))
		updates["password"] = encodedPassword
	}

	return s.CustomerisrRepo.UpdateCustomerWithMap(CustomerID, updates)
}

func (s *CustomerService) SignIn(dto models.LoginResp) (string, error) {
	Customer, err := s.CustomerisrRepo.FindByEmail(dto.Email)
	if err != nil {
		return "", errors.New("อีเมลไม่ถูกต้อง")
	}

	if Customer.CustomerID == "" {
		return "", errors.New("ไม่พบผู้ใช้")
	}

	if Customer.Status == "disable" {
		return "", errors.New("บัญชีนี้ถูกปิดการใช้งาน")
	}

	if !utils.Compare(dto.Password, Customer.Password) {
		return "", errors.New("รหัสผ่านไม่ถูกต้อง")
	}

	jwtSecretKey := []byte(viper.GetString("token.secret_key"))
	claims := jwt.MapClaims{
		"customer_id": Customer.CustomerID,
		"firstname":   Customer.Firstname,
		"lastname":    Customer.Lastname,
		"status":      Customer.Status,
		"iat":         time.Now().Unix(),
		"exp":         time.Now().Add(time.Hour * 24).Unix(),
	}

	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := jwtToken.SignedString(jwtSecretKey)
	if err != nil {
		return "", errors.New("เกิดข้อผิดพลาดในการเซ็นชื่อ JWT")
	}

	return signedToken, nil
}

func (s *CustomerService) GetProfileByID(CustomerID string) (models.CustomerReq, error) {
	Customer, err := s.CustomerisrRepo.GetCustomerByID(CustomerID)
	if err != nil {
		return models.CustomerReq{}, err
	}

	CustomerReq := models.CustomerReq{
		Firstname: Customer.Firstname,
		Lastname:  Customer.Lastname,
		Email:     Customer.Email,
	}

	return CustomerReq, nil
}

func (s *CustomerService) GetCustomerByID(CustomerID string) (models.CustomerReq, error) {
	// ดึงข้อมูล Customer จาก repository
	Customer, err := s.CustomerisrRepo.GetCustomerByID(CustomerID)
	if err != nil {
		return models.CustomerReq{}, err
	}

	// สร้างโครงสร้าง CustomerReq
	CustomerReq := models.CustomerReq{
		Firstname: Customer.Firstname,
		Lastname:  Customer.Lastname,
		Email:     Customer.Email,
	}

	return CustomerReq, nil
}

func (s *CustomerService) GetAllCustomer() ([]models.CustomerReqAll, error) {
	domainRequests, err := s.CustomerisrRepo.GetAllCustomer()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all Customer")
	}

	var requests []models.CustomerReqAll

	for _, domainRequest := range domainRequests {
		request := models.CustomerReqAll{
			CustomerID: domainRequest.CustomerID,
			Firstname:  domainRequest.Firstname,
			Lastname:   domainRequest.Lastname,
			Email:      domainRequest.Email,
		}
		requests = append(requests, request)
	}

	return requests, nil
}
