package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type CompanyHandler struct {
	Service services.CompanyService
}

func NewCompanyHandler(service services.CompanyService) *CompanyHandler {
	return &CompanyHandler{Service: service}
}

func (h *CompanyHandler) CreateCompanysHandler(c *fiber.Ctx) error {
	var req []models.CompanyResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}

	err := h.Service.CreateCompanyService(req)
	if err != nil {
		log.Println("Error creating Company:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Company",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "company list successfully",
	})
}

func (h *CompanyHandler) GetAllCompanyHandler(c *fiber.Ctx) error {
	Company, err := h.Service.GetAllCompanyservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(Company)
}

func (h *CompanyHandler) GetAllCompanyAdminHandler(c *fiber.Ctx) error {
	Company, err := h.Service.GetAllCompanyAdminService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(Company)
}

func (h *CompanyHandler) GetCompanyByIDHandler(c *fiber.Ctx) error {
	companyID := c.Params("company_id")
	if companyID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ company_id"})
	}

	companyContents, err := h.Service.GetCompanyByIDService(companyID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *CompanyHandler) UpdateCompanyHandler(c *fiber.Ctx) error {
	companyID := c.Params("company_id")
	if companyID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "company ID is required",
		})
	}

	var updatedFields map[string]interface{}
	if err := c.BodyParser(&updatedFields); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid input",
		})
	}

	err := h.Service.UpdateCompanyService(companyID, updatedFields)
	if err != nil {
		log.Printf("Error updating company : %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update job position",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "company updated successfully",
	})
}
