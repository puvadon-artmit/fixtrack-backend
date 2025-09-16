package handlers

import (
	"backend/internal/core/models"
	servicesports "backend/internal/core/ports/services"
	"backend/internal/pkgs/utils"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type RepairOrderListHandler struct {
	Service servicesports.RepairOrderListService
}

func NewRepairOrderListHandler(service servicesports.RepairOrderListService) *RepairOrderListHandler {
	return &RepairOrderListHandler{Service: service}
}

func (h *RepairOrderListHandler) CreateRepairRequestHandler(c *fiber.Ctx) error {
	var req models.RepairRequestResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.Service == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.Service.CreateRepairRequestService(req)
	if err != nil {
		log.Println("Error creating repair request:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create repair request",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Repair request created successfully",
	})
}

func (h *RepairOrderListHandler) CreateAttachmentHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read file",
		})
	}
	defer fileData.Close()

	documentURL, err := utils.UploadSignedUrl("attachment", file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload file",
		})
	}

	fileSizeKB := float64(file.Size) / 1024
	fileSizeMB := fileSizeKB / 1024

	var fileSizeFormatted string
	if fileSizeMB >= 1 {
		fileSizeFormatted = fmt.Sprintf("%.2f MB", fileSizeMB)
	} else {
		fileSizeFormatted = fmt.Sprintf("%.2f KB", fileSizeKB)
	}

	DocumentResp := models.AttachmentResp{
		ID:              uuid.New().String(),
		RepairRequestID: c.FormValue("repair_request_id"),
		FileName:        file.Filename,
		ContentType:     file.Header.Get("Content-Type"),
		Stage:           c.FormValue("stage"),
		ObjectKey:       documentURL,
		Size:            int64(file.Size),
	}

	err = h.Service.CreateAttachmentService(DocumentResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create attachment",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":   "attachment created successfully",
		"file_size": fileSizeFormatted,
	})
}

func (h *RepairOrderListHandler) CreateStatusChangeHandler(c *fiber.Ctx) error {
	var req models.StatusChangeResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.Service == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.Service.CreateStatusChangeService(req)
	if err != nil {
		log.Println("Error creating  status change:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create  status change",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Status change created successfully",
	})
}

func (h *RepairOrderListHandler) GetRepairRequestWithDetailsService(c *fiber.Ctx) error {
	customerID := c.Query("customer_id")

	if customerID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "customer_id is required",
		})
	}

	repairRequest, err := h.Service.GetRepairRequestWithDetailsService(customerID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(repairRequest)
}
