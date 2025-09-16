package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type InvestmentHandler struct {
	InvestmentSrv services.InvestmentService
}

func NewInvestmentHandler(InvestmentSrv services.InvestmentService) *InvestmentHandler {
	return &InvestmentHandler{InvestmentSrv: InvestmentSrv}
}

func (h *InvestmentHandler) GetAllInvestmentsHandler(c *fiber.Ctx) error {
	Investments, err := h.InvestmentSrv.GetAllInvestmentService()
	if err != nil {
		log.Println("Error fetching Investments:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch Investment data",
		})
	}
	return c.JSON(Investments)
}

func (h *InvestmentHandler) CreateInvestmentHandler(c *fiber.Ctx) error {
	var req models.InvestmentResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}

	if h.InvestmentSrv == nil {
		log.Println("Investment service is not available")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service not available at this time",
		})
	}

	err := h.InvestmentSrv.CreateInvestmentService(req)
	if err != nil {
		log.Println("Error creating Investment:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Investment",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Investment created successfully",
	})
}

func (h *InvestmentHandler) GetInvestmentsByDateRange(c *fiber.Ctx) error {
	var req struct {
		StartDate  string  `json:"startDate"`
		EndDate    string  `json:"endDate"`
		Investment float64 `json:"investment,omitempty"`
		Shares     int     `json:"shares,omitempty"`
	}

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request body",
		})
	}

	if req.StartDate == "" || req.EndDate == "" || (req.Investment <= 0 && req.Shares <= 0) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "StartDate, EndDate, and either Investment or Shares are required",
		})
	}

	_, result, err := h.InvestmentSrv.GetInvestmentsByDateRange(req.StartDate, req.EndDate, req.Investment, req.Shares)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"result": result,
	})
}
