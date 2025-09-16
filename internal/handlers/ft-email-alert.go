package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type EmailAlertHandler struct {
	Service services.EmailAlertService
}

func NewEmailAlertHandler(service services.EmailAlertService) *EmailAlertHandler {
	return &EmailAlertHandler{Service: service}
}

func (h *EmailAlertHandler) CreateEmailAlertHandler(c *fiber.Ctx) error {
	var req models.EmailAlertResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateEmailAlertService(req)
	if err != nil {
		log.Println("Error creating EmailAlert:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create EmailAlert",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "EmailAlert successfully created",
	})
}

func (h *EmailAlertHandler) GetAllEmailAlertHandler(c *fiber.Ctx) error {
	EmailAlert, err := h.Service.GetAllEmailAlertservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(EmailAlert)
}
