package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type DocumentHandler struct {
	Service services.DocumentService
}

func NewDocumentHandler(service services.DocumentService) *DocumentHandler {
	return &DocumentHandler{Service: service}
}

func (h *DocumentHandler) CreateDocumentHandler2(c *fiber.Ctx) error {
	var req models.DocumentResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateDocumentService(req)
	if err != nil {
		log.Println("Error creating Document:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Document",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Document successfully created",
	})
}

func (h *DocumentHandler) CreateDocumentHandler(c *fiber.Ctx) error {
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

	documentURL, err := h.Service.UploadSignedUrlDocument(file.Filename, fileData)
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

	DocumentResp := models.DocumentResp{
		DocumentID:   uuid.New().String(),
		DocumentName: c.FormValue("DocumentName"),
		TypeDocument: c.FormValue("TypeDocument"),
		FileSize:     fileSizeFormatted,
		DocumentLink: documentURL,
	}

	err = h.Service.CreateDocumentService(DocumentResp)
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

func (h *DocumentHandler) GetAllDocumentHandler(c *fiber.Ctx) error {
	Document, err := h.Service.GetAllDocumentservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(Document)
}

func (h *DocumentHandler) GetAllDocumentAdminHandler(c *fiber.Ctx) error {
	Document, err := h.Service.GetAllDocumentAdminService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(Document)
}

func (h *DocumentHandler) GetDocumentByTypeDocumentHandler(c *fiber.Ctx) error {
	name := c.Query("type_document")

	DocumentRequests, err := h.Service.GetDocumentByTypeDocumentService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(DocumentRequests)
}

func (h *DocumentHandler) GetDocumentAdminByIDHandler(c *fiber.Ctx) error {
	documentID := c.Params("document_id")

	DocumentRequests, err := h.Service.GetDocumentAdminByIDService(documentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(DocumentRequests)
}

func (h *DocumentHandler) UpdateDocumentHandler(c *fiber.Ctx) error {
	DocumentID := c.Params("document_id")

	DocumentName := c.FormValue("DocumentName")
	DocumentLink := c.FormValue("DocumentLink")
	TypeDocument := c.FormValue("TypeDocument")
	Status := c.FormValue("Status")

	Content, err := h.Service.GetDocumentAdminByIDService(DocumentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if DocumentName != "" {
		updatedFields["DocumentName"] = DocumentName
	}
	if DocumentLink != "" {
		updatedFields["DocumentLink"] = DocumentLink
	}
	if TypeDocument != "" {
		updatedFields["TypeDocument"] = TypeDocument
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}

	file, err := c.FormFile("DocumentLink")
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

		if len(Content) > 0 && Content[0].DocumentLink != "" {
			if err := h.Service.DeleteOldImage(Content[0].DocumentLink); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.Service.UploadSignedUrlDocument(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["DocumentLink"] = imageURL
	}

	err = h.Service.UpdateDocumentService(DocumentID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Company video updated successfully",
	})
}

func (h *DocumentHandler) DeleteDocumentHandler(c *fiber.Ctx) error {
	DocumentID := c.Params("document_id")
	if DocumentID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "DocumentID is required",
		})
	}

	Documents, err := h.Service.GetDocumentAdminByIDService(DocumentID)
	if err != nil || len(Documents) == 0 {
		log.Println("Error retrieving Document:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Document not found",
			"error":   "no Document data",
		})
	}

	Document := Documents[0]

	if Document.DocumentLink != "" {
		err = h.Service.DeleteOldImage(Document.DocumentLink)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.Service.DeleteDocumentService(DocumentID)
	if err != nil {
		log.Println("Error deleting Document:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete Document",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Document deleted successfully",
	})
}
