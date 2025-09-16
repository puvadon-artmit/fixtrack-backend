package handlers

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"errors"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v4"
	"github.com/spf13/viper"
)

type CustomerHandler struct {
	CustomerSrv services.CustomerService
}

func NewCustomerHandler(insSrv services.CustomerService) *CustomerHandler {
	return &CustomerHandler{CustomerSrv: insSrv}
}

func (h *CustomerHandler) LoginHandler(c *fiber.Ctx) error {
	var loginData models.LoginResp
	if err := c.BodyParser(&loginData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ข้อมูลไม่ถูกต้อง",
		})
	}

	token, err := h.CustomerSrv.SignIn(loginData)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "เข้าสู่ระบบสำเร็จ",
		"token":   token,
	})
}

func (h *CustomerHandler) GetProfileHandler(c *fiber.Ctx) error {
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized access",
		})
	}

	tokenString := ""
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		tokenString = authHeader[7:]
	} else {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid authorization header",
		})
	}

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token")
		}
		return []byte(viper.GetString("token.secret_key")), nil
	})

	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid token",
		})
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized access",
		})
	}

	customerID := claims["customer_id"].(string)
	result, err := h.CustomerSrv.GetProfileByID(customerID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status": "error",
			"error":  err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"result": result,
	})
}

func (h *CustomerHandler) GetCustomerByIDHandler(c *fiber.Ctx) error {
	CustomerID := c.Params("customer_id")
	if CustomerID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ customer_id"})
	}

	companyContents, err := h.CustomerSrv.GetCustomerByID(CustomerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *CustomerHandler) CreateCustomerHandler(c *fiber.Ctx) error {
	var req models.CustomerResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.CustomerSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.CustomerSrv.CreateCustomerService(req)
	if err != nil {
		log.Println("Error creating  Customer:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create  Customer",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Customer  created successfully",
	})
}

func (h *CustomerHandler) GetAllCustomerHandler(c *fiber.Ctx) error {
	Companies, err := h.CustomerSrv.GetAllCustomer()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to customer ",
		})
	}

	return c.Status(fiber.StatusOK).JSON(Companies)
}

func (h *CustomerHandler) UpdateCustomerHandler(c *fiber.Ctx) error {
	CustomerID := c.Params("customer_id")

	var updatedQuestion domains.Customer
	if err := c.BodyParser(&updatedQuestion); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	updates := map[string]interface{}{}

	if updatedQuestion.Firstname != "" {
		updates["firstname"] = updatedQuestion.Firstname
	}
	if updatedQuestion.Lastname != "" {
		updates["lastname"] = updatedQuestion.Lastname
	}
	if updatedQuestion.Email != "" {
		updates["email"] = updatedQuestion.Email
	}
	if updatedQuestion.Password != "" {
		updates["password"] = updatedQuestion.Password
	}
	if updatedQuestion.Status != "" {
		updates["status"] = updatedQuestion.Status
	}

	err := h.CustomerSrv.UpdateCustomerWithMapService(CustomerID, updates)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "Customer updated successfully"})
}
