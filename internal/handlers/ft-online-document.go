package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"fmt"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type OnlineDocumentHandler struct {
	Service services.OnlineDocumentService
}

func NewOnlineDocumentHandler(service services.OnlineDocumentService) *OnlineDocumentHandler {
	return &OnlineDocumentHandler{Service: service}
}

func (h *OnlineDocumentHandler) CreateOnlineDocumentHandler2(c *fiber.Ctx) error {
	var req models.OnlineDocumentResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateOnlineDocumentService(req)
	if err != nil {
		log.Println("Error creating OnlineDocument:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create OnlineDocument",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "OnlineDocument successfully created",
	})
}

func (h *OnlineDocumentHandler) CreateOnlineDocumentHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("DocumentLink")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "OnlineDocument file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read OnlineDocument file",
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

	OnlineDocumentURL, err := h.Service.UploadSignedUrlOnlineDocument(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload OnlineDocument",
		})
	}

	OnlineDocumentResp := models.OnlineDocumentResp{
		OnlineDocumentID:       uuid.New().String(),
		OnlineDocumentName:     c.FormValue("OnlineDocumentName"),
		OnlineDocumentCategory: c.FormValue("OnlineDocumentCategory"),
		FileSize:               fileSizeFormatted,
		OnlineDocumentLink:     c.FormValue("OnlineDocumentLink"),
		DocumentLink:           OnlineDocumentURL,
	}

	err = h.Service.CreateOnlineDocumentService(OnlineDocumentResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "executive board created successfully",
	})
}

func (h *OnlineDocumentHandler) GetAllOnlineDocumentHandler(c *fiber.Ctx) error {
	OnlineDocument, err := h.Service.GetAllOnlineDocumentservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(OnlineDocument)
}

func (h *OnlineDocumentHandler) GetOnlineDocumentByTypeOnlineDocumentHandler(c *fiber.Ctx) error {
	name := c.Query("online_document_category")

	OnlineDocumentRequests, err := h.Service.GetOnlineDocumentByOnlineDocumentCategoryService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(OnlineDocumentRequests)
}

func (h *OnlineDocumentHandler) GetOnlineDocumentByOnlineDocumentNameHandler(c *fiber.Ctx) error {
	name := c.Query("online_document_name")

	OnlineDocumentRequests, err := h.Service.GetOnlineDocumentByOnlineDocumentNameService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(OnlineDocumentRequests)
}

func (h *OnlineDocumentHandler) GetOnlineDocumentByIDHandler(c *fiber.Ctx) error {
	onlineDocumentID := c.Params("online_document_id")

	OnlineDocumentRequests, err := h.Service.GetOnlineDocumentByIDService(onlineDocumentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(OnlineDocumentRequests)
}

func (h *OnlineDocumentHandler) GetAllOnlineDocumentAdminHandler(c *fiber.Ctx) error {
	OnlineDocument, err := h.Service.GetOnlineDocumenAdmin()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(OnlineDocument)
}

func (h *OnlineDocumentHandler) UpdatePolicyDocumentHandler(c *fiber.Ctx) error {
	policyDocumentID := c.Params("online_document_id")

	OnlineDocumentName := c.FormValue("OnlineDocumentName")
	DocumentLink := c.FormValue("DocumentLink")
	OnlineDocumentCategory := c.FormValue("OnlineDocumentCategory")
	OnlineDocumentLink := c.FormValue("OnlineDocumentLink")
	Status := c.FormValue("Status")

	Content, err := h.Service.GetOnlineDocumentByIDService(policyDocumentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if OnlineDocumentName != "" {
		updatedFields["OnlineDocumentName"] = OnlineDocumentName
	}
	if DocumentLink != "" {
		updatedFields["DocumentLink"] = DocumentLink
	}
	if OnlineDocumentCategory != "" {
		updatedFields["OnlineDocumentCategory"] = OnlineDocumentCategory
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}
	if OnlineDocumentLink != "" {
		updatedFields["OnlineDocumentLink"] = OnlineDocumentLink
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
			if err := h.Service.DeleteFile(Content[0].DocumentLink); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.Service.UploadSignedUrlOnlineDocument(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["DocumentLink"] = imageURL
	}

	err = h.Service.UpdateOnlineDocumentService(policyDocumentID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Company video updated successfully",
	})
}

func (h *OnlineDocumentHandler) DeleteOnlineDocumentHandler(c *fiber.Ctx) error {
	OnlineDocumentID := c.Params("online_document_id")
	if OnlineDocumentID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "OnlineDocumentID is required",
		})
	}

	OnlineDocuments, err := h.Service.GetOnlineDocumentByIDService(OnlineDocumentID)
	if err != nil || len(OnlineDocuments) == 0 {
		log.Println("Error retrieving OnlineDocument:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "OnlineDocument not found",
			"error":   "no OnlineDocument data",
		})
	}

	OnlineDocument := OnlineDocuments[0]

	if OnlineDocument.DocumentLink != "" {
		err = h.Service.DeleteFile(OnlineDocument.DocumentLink)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.Service.DeleteOnlineDocumentService(OnlineDocumentID)
	if err != nil {
		log.Println("Error deleting OnlineDocument:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete OnlineDocument",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "OnlineDocument deleted successfully",
	})
}
