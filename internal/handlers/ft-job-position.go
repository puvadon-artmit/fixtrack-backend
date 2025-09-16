package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type JobPositionHandler struct {
	Service services.JobPositionService
}

func NewJobPositionHandler(service services.JobPositionService) *JobPositionHandler {
	return &JobPositionHandler{Service: service}
}

func (h *JobPositionHandler) CreateJobPositionHandler(c *fiber.Ctx) error {
	var req models.JobPositionResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateJobPositionService(req)
	if err != nil {
		log.Println("Error creating JobPosition:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create JobPosition",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "JobPosition successfully created",
	})
}

func (h *JobPositionHandler) GetAllJobPositionHandler(c *fiber.Ctx) error {
	JobPosition, err := h.Service.GetAllJobPositionservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(JobPosition)
}

func (h *JobPositionHandler) GetAllJobPositionAdminHandler(c *fiber.Ctx) error {
	JobPosition, err := h.Service.GetAllJobPositionAdminService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(JobPosition)
}

func (h *JobPositionHandler) GetJobPositionByIDHandler(c *fiber.Ctx) error {
	companyContentType := c.Params("job_position_id")
	if companyContentType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ job_position_id"})
	}

	companyContents, err := h.Service.GetJobPositionByIDService(companyContentType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *JobPositionHandler) UpdateJobPositionHandler(c *fiber.Ctx) error {
	jobPositionID := c.Params("job_position_id")
	if jobPositionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Job position ID is required",
		})
	}

	var updatedFields map[string]interface{}
	if err := c.BodyParser(&updatedFields); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid input",
		})
	}

	err := h.Service.UpdateJobPositionService(jobPositionID, updatedFields)
	if err != nil {
		log.Printf("Error updating job position: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update job position",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Job position updated successfully",
	})
}

func (h *JobPositionHandler) DeleteJobPositionHandler(c *fiber.Ctx) error {
	JobPositionID := c.Params("job_position_id")
	if JobPositionID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "JobPositionID is required",
		})
	}

	JobPositions, err := h.Service.GetJobPositionByIDService(JobPositionID)
	if err != nil || len(JobPositions) == 0 {
		log.Println("Error retrieving JobPosition:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "JobPosition not found",
			"error":   "no JobPosition data",
		})
	}

	err = h.Service.DeleteJobPositionService(JobPositionID)
	if err != nil {
		log.Println("Error deleting JobPosition:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete JobPosition",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "JobPosition deleted successfully",
	})
}
