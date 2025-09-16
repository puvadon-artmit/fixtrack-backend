package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type ComplaintHandler struct {
	ComplaintSrv services.ComplaintService
}

func NewComplaintHandler(ComplaintSrv services.ComplaintService) *ComplaintHandler {
	return &ComplaintHandler{ComplaintSrv: ComplaintSrv}
}

func (h *ComplaintHandler) GetAllComplaintsHandler(c *fiber.Ctx) error {
	Complaints, err := h.ComplaintSrv.GetAllComplaintService()
	if err != nil {
		log.Println("Error fetching Complaints:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch Complaint data",
		})
	}
	return c.JSON(Complaints)
}

func (h *ComplaintHandler) CreateComplaintHandler(c *fiber.Ctx) error {
	var req models.ComplaintResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}

	if h.ComplaintSrv == nil {
		log.Println("complaint service is not available")
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service not available at this time",
		})
	}

	err := h.ComplaintSrv.CreateComplaintService(req)
	if err != nil {
		log.Println("Error creating Complaint:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Complaint",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Complaint created successfully",
	})
}
