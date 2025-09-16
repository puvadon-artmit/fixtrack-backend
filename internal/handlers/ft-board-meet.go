package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"fmt"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type BoardMeetHandler struct {
	Service services.BoardMeetService
}

func NewBoardMeetHandler(service services.BoardMeetService) *BoardMeetHandler {
	return &BoardMeetHandler{Service: service}
}

func (h *BoardMeetHandler) CreateBoardMeetHandler2(c *fiber.Ctx) error {
	var req models.BoardMeetResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateBoardMeetService(req)
	if err != nil {
		log.Println("Error creating BoardMeet:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create BoardMeet",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "BoardMeet successfully created",
	})
}

func (h *BoardMeetHandler) CreateBoardMeetHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("DocumentLink")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "BoardMeet file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read BoardMeet file",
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

	yearStr := c.FormValue("Year")
	year, err := strconv.ParseInt(yearStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid year format",
		})
	}

	BoardMeetURL, err := h.Service.UploadSignedUrlBoardMeet(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload BoardMeet",
		})
	}

	BoardMeetResp := models.BoardMeetResp{
		BoardMeetID:     uuid.New().String(),
		MeetingName:     c.FormValue("MeetingName"),
		MeetingCategory: c.FormValue("MeetingCategory"),
		Year:            year,
		FileSize:        fileSizeFormatted,
		DocumentLink:    BoardMeetURL,
	}

	err = h.Service.CreateBoardMeetService(BoardMeetResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "executive board created successfully",
	})
}

func (h *BoardMeetHandler) GetAllBoardMeetHandler(c *fiber.Ctx) error {
	BoardMeet, err := h.Service.GetAllBoardMeetservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(BoardMeet)
}

func (h *BoardMeetHandler) GetAllBoardMeetAdminHandler(c *fiber.Ctx) error {
	BoardMeet, err := h.Service.GetAllBoardMeetAdminService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(BoardMeet)
}

func (h *BoardMeetHandler) GetBoardMeetByTypeBoardMeetHandler(c *fiber.Ctx) error {
	name := c.Query("type_BoardMeet")

	BoardMeetRequests, err := h.Service.GetBoardMeetByTypeBoardMeetService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(BoardMeetRequests)
}

func (h *BoardMeetHandler) GetBoardMeetByIDHandler(c *fiber.Ctx) error {
	name := c.Params("board_meet_id")

	DocumentRequests, err := h.Service.GetBoardMeetByIDService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(DocumentRequests)
}

func (h *BoardMeetHandler) UpdateDocumentHandler(c *fiber.Ctx) error {
	BoardMeetID := c.Params("board_meet_id")

	MeetingName := c.FormValue("MeetingName")
	DocumentLink := c.FormValue("DocumentLink")
	MeetingCategory := c.FormValue("MeetingCategory")
	Year := c.FormValue("Year")
	Status := c.FormValue("Status")

	Content, err := h.Service.GetBoardMeetByIDService(BoardMeetID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if MeetingName != "" {
		updatedFields["MeetingName"] = MeetingName
	}
	if DocumentLink != "" {
		updatedFields["DocumentLink"] = DocumentLink
	}
	if MeetingCategory != "" {
		updatedFields["MeetingCategory"] = MeetingCategory
	}
	if Year != "" {
		updatedFields["Year"] = Year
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
			if err := h.Service.DeleteOldfile(Content[0].DocumentLink); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.Service.UploadSignedUrlBoardMeet(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["DocumentLink"] = imageURL
	}

	err = h.Service.UpdateBoardMeetService(BoardMeetID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Company video updated successfully",
	})
}

func (h *BoardMeetHandler) DeleteBoardMeetHandler(c *fiber.Ctx) error {
	BoardMeetID := c.Params("board_meet_id")
	if BoardMeetID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "BoardMeetID is required",
		})
	}

	BoardMeets, err := h.Service.GetBoardMeetByIDService(BoardMeetID)
	if err != nil || len(BoardMeets) == 0 {
		log.Println("Error retrieving BoardMeet:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "BoardMeet not found",
			"error":   "no BoardMeet data",
		})
	}

	BoardMeet := BoardMeets[0]

	if BoardMeet.DocumentLink != "" {
		err = h.Service.DeleteOldfile(BoardMeet.DocumentLink)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.Service.DeleteBoardMeetService(BoardMeetID)
	if err != nil {
		log.Println("Error deleting BoardMeet:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete BoardMeet",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "BoardMeet deleted successfully",
	})
}
