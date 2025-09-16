package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"fmt"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type LatestNewsHandler struct {
	Service services.LatestNewsService
}

func NewLatestNewsHandler(service services.LatestNewsService) *LatestNewsHandler {
	return &LatestNewsHandler{Service: service}
}

func (h *LatestNewsHandler) CreateLatestNewsHandler(c *fiber.Ctx) error {
	var DocumentURL string
	var fileSizeFormatted string

	file, err := c.FormFile("NewsDocument")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		fileSizeKB := float64(file.Size) / 1024
		fileSizeMB := fileSizeKB / 1024

		if fileSizeMB >= 1 {
			fileSizeFormatted = fmt.Sprintf("%.2f MB", fileSizeMB)
		} else {
			fileSizeFormatted = fmt.Sprintf("%.2f KB", fileSizeKB)
		}

		DocumentURL, err = h.Service.UploadSignedUrlLatestNewsImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
	} else {
		DocumentURL = ""
		fileSizeFormatted = ""
	}

	LatestNewsBoardResp := models.LatestNewsResp{
		LatestNewsID: uuid.New().String(),
		NewsTitle:    c.FormValue("NewsTitle"),
		NewsDocument: DocumentURL,
		FileSize:     fileSizeFormatted,
		CreatedAt:    time.Now(),
	}

	err = h.Service.CreateLatestNewsService(LatestNewsBoardResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create LatestNews board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "LatestNews board created successfully",
	})
}

func (h *LatestNewsHandler) GetAllLatestNewsHandler(c *fiber.Ctx) error {
	LatestNews, err := h.Service.GetAllLatestNewsservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(LatestNews)
}

func (h *LatestNewsHandler) GetAllLatestNewsAdminHandler(c *fiber.Ctx) error {
	LatestNews, err := h.Service.GetAllLatestNewAdminService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(LatestNews)
}

func (h *LatestNewsHandler) GetLatestNewByIDHandler(c *fiber.Ctx) error {
	latestNewsID := c.Params("latest_news_id")
	if latestNewsID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ latest_news_id"})
	}

	companyContents, err := h.Service.GetLatestNewByIDService(latestNewsID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *LatestNewsHandler) DeleteLatestNewsHandler(c *fiber.Ctx) error {
	LatestNewsID := c.Params("latest_news_id")
	if LatestNewsID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "LatestNewsID is required",
		})
	}

	LatestNews, err := h.Service.GetLatestNewByIDService(LatestNewsID)
	if err != nil || len(LatestNews) == 0 {
		log.Println("Error retrieving LatestNews:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "LatestNews not found",
			"error":   "no LatestNews data",
		})
	}

	Document := LatestNews[0]

	if Document.NewsDocument != "" {
		err = h.Service.DeleteOldImage(Document.NewsDocument)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.Service.DeleteLatestNewsService(LatestNewsID)
	if err != nil {
		log.Println("Error deleting LatestNews:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete LatestNews",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "LatestNews deleted successfully",
	})
}

func (h *LatestNewsHandler) UpdateLatestNewHandler(c *fiber.Ctx) error {
	latestNewsID := c.Params("latest_news_id")

	NewsTitle := c.FormValue("NewsTitle")
	Status := c.FormValue("Status")

	Content, err := h.Service.GetLatestNewByIDService(latestNewsID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if NewsTitle != "" {
		updatedFields["NewsTitle"] = NewsTitle
	}

	if Status != "" {
		updatedFields["Status"] = Status
	}

	file, err := c.FormFile("NewsDocument")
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

		if len(Content) > 0 && Content[0].NewsDocument != "" {
			if err := h.Service.DeleteOldImage(Content[0].NewsDocument); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.Service.UploadSignedUrlLatestNewsImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["NewsDocument"] = imageURL
	}

	err = h.Service.UpdateLatestNewService(latestNewsID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "latest new updated successfully",
	})
}
