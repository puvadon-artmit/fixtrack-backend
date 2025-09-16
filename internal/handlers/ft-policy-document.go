package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type PolicyDocumentsHandler struct {
	PolicyDocumentsSrv services.PolicyDocumentServices
}

func NewPolicyDocumentsHandler(PolicyDocumentsSrv services.PolicyDocumentServices) *PolicyDocumentsHandler {
	return &PolicyDocumentsHandler{PolicyDocumentsSrv: PolicyDocumentsSrv}
}

// func (h *PolicyDocumentsHandler) GetAllPolicyDocumentssHandler(c *fiber.Ctx) error {
// 	PolicyDocumentss, err := h.PolicyDocumentsSrv.GetAllService()
// 	if err != nil {
// 		log.Println("Error fetching PolicyDocumentss:", err)
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Failed to fetch PolicyDocuments data",
// 		})
// 	}
// 	return c.JSON(PolicyDocumentss)
// }

func (h *PolicyDocumentsHandler) CreatePolicyDocumentsHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("DocumentFile")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "document file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read document file",
		})
	}
	defer fileData.Close()

	documentURL, err := h.PolicyDocumentsSrv.UploadSignedUrlPolicyDocument(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload document",
		})
	}

	// แปลงขนาดไฟล์เป็น KB และ MB
	fileSizeKB := float64(file.Size) / 1024
	fileSizeMB := fileSizeKB / 1024

	var fileSizeFormatted string
	if fileSizeMB >= 1 {
		fileSizeFormatted = fmt.Sprintf("%.2f MB", fileSizeMB)
	} else {
		fileSizeFormatted = fmt.Sprintf("%.2f KB", fileSizeKB)
	}

	DocumentResp := models.PolicyDocumentResp{
		PolicyDocumentID: uuid.New().String(),
		TopicDocument:    c.FormValue("TopicDocument"),
		Topic:            c.FormValue("Topic"),
		Panel:            c.FormValue("Panel"),
		FileSize:         fileSizeFormatted,
		FilePath:         documentURL,
	}

	err = h.PolicyDocumentsSrv.CreatePolicyDocumentService(DocumentResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message":   "executive board created successfully",
		"file_size": fileSizeFormatted,
	})
}

func (h *PolicyDocumentsHandler) GetAllPolicyDocumentsHandler(c *fiber.Ctx) error {
	policyDocuments, err := h.PolicyDocumentsSrv.GetAllPolicyDocumentAdminService()
	if err != nil {
		log.Println("Error fetching policy documents:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch policy documents data",
		})
	}
	return c.JSON(policyDocuments)
}

func (h *PolicyDocumentsHandler) GetAllPolicyDocumentsAdminHandler(c *fiber.Ctx) error {
	policyDocuments, err := h.PolicyDocumentsSrv.GetAllPolicyDocumentAdminService()
	if err != nil {
		log.Println("Error fetching policy documents admin : ", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch policy documents data admin ",
		})
	}
	return c.JSON(policyDocuments)
}

func (h *PolicyDocumentsHandler) GetPolicyDocumentByIDHandler(c *fiber.Ctx) error {
	policyDocumentID := c.Params("policy_document_id")

	DocumentRequests, err := h.PolicyDocumentsSrv.GetPolicyDocumentByIDService(policyDocumentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(DocumentRequests)
}

func (h *PolicyDocumentsHandler) UpdatePolicyDocumentHandler(c *fiber.Ctx) error {
	policyDocumentID := c.Params("policy_document_id")

	TopicDocument := c.FormValue("TopicDocument")
	FilePath := c.FormValue("FilePath")
	Topic := c.FormValue("Topic")
	Panel := c.FormValue("Panel")
	Status := c.FormValue("Status")

	Content, err := h.PolicyDocumentsSrv.GetPolicyDocumentByIDService(policyDocumentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if TopicDocument != "" {
		updatedFields["TopicDocument"] = TopicDocument
	}
	if FilePath != "" {
		updatedFields["FilePath"] = FilePath
	}
	if Topic != "" {
		updatedFields["Topic"] = Topic
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}
	if Panel != "" {
		updatedFields["Panel"] = Panel
	}

	file, err := c.FormFile("FilePath")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read file",
			})
		}
		defer fileData.Close()

		fileSizeKB := float64(file.Size) / 1024
		fileSizeMB := fileSizeKB / 1024

		var fileSizeFormatted string
		if fileSizeMB >= 1 {
			fileSizeFormatted = fmt.Sprintf("%.2f MB", fileSizeMB)
		} else {
			fileSizeFormatted = fmt.Sprintf("%.2f KB", fileSizeKB)
		}

		updatedFields["FileSize"] = fileSizeFormatted

		if len(Content) > 0 && Content[0].FilePath != "" {
			if err := h.PolicyDocumentsSrv.DeleteOldImage(Content[0].FilePath); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.PolicyDocumentsSrv.UploadSignedUrlPolicyDocument(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["FilePath"] = imageURL
	}

	err = h.PolicyDocumentsSrv.UpdatePolicyDocumentService(policyDocumentID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Company video updated successfully",
	})
}

func (h *PolicyDocumentsHandler) DeletePolicyDocumentsHandler(c *fiber.Ctx) error {
	PolicyDocumentsID := c.Params("policy_document_id")
	if PolicyDocumentsID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "PolicyDocumentsID is required",
		})
	}

	PolicyDocumentss, err := h.PolicyDocumentsSrv.GetPolicyDocumentByIDService(PolicyDocumentsID)
	if err != nil || len(PolicyDocumentss) == 0 {
		log.Println("Error retrieving PolicyDocuments:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "PolicyDocuments not found",
			"error":   "no PolicyDocuments data",
		})
	}

	PolicyDocuments := PolicyDocumentss[0]

	if PolicyDocuments.FilePath != "" {
		err = h.PolicyDocumentsSrv.DeleteOldImage(PolicyDocuments.FilePath)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.PolicyDocumentsSrv.DeletePolicyDocumentService(PolicyDocumentsID)
	if err != nil {
		log.Println("Error deleting PolicyDocuments:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete PolicyDocuments",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "PolicyDocuments deleted successfully",
	})
}
