package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type WhistleBlowingsHandler struct {
	WhistleBlowingsSrv services.WhistleBlowingServices
}

func NewWhistleBlowingsHandler(WhistleBlowingsSrv services.WhistleBlowingServices) *WhistleBlowingsHandler {
	return &WhistleBlowingsHandler{WhistleBlowingsSrv: WhistleBlowingsSrv}
}

// func (h *WhistleBlowingsHandler) GetAllWhistleBlowingssHandler(c *fiber.Ctx) error {
// 	WhistleBlowingss, err := h.WhistleBlowingsSrv.GetAllService()
// 	if err != nil {
// 		log.Println("Error fetching WhistleBlowingss:", err)
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Failed to fetch WhistleBlowings data",
// 		})
// 	}
// 	return c.JSON(WhistleBlowingss)
// }

func (h *WhistleBlowingsHandler) CreateWhistleBlowingsHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("DocumentFile")
	var documentURL string

	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read document file",
			})
		}
		defer fileData.Close()

		documentURL, err = h.WhistleBlowingsSrv.UploadSignedUrlWhistleBlowing(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload document",
			})
		}
	}

	DocumentResp := models.WhistleBlowingResp{
		WhistleBlowingID:      uuid.New().String(),
		DisclosureInformation: c.FormValue("DisclosureInformation"),
		Topic:                 c.FormValue("Topic"),
		FullName:              c.FormValue("FullName"),
		Email:                 c.FormValue("Email"),
		Telephone:             c.FormValue("Telephone"),
		ComplaintDetail:       c.FormValue("ComplaintDetail"),
		ComplaintFile:         documentURL,
	}

	err = h.WhistleBlowingsSrv.CreateWhistleBlowingService(DocumentResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "whistle blowing board created successfully",
	})
}

func (h *WhistleBlowingsHandler) GetAllWhistleBlowingsHandler(c *fiber.Ctx) error {
	WhistleBlowings, err := h.WhistleBlowingsSrv.GetAllWhistleBlowingService()
	if err != nil {
		log.Println("Error fetching policy documents:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch policy documents data",
		})
	}
	return c.JSON(WhistleBlowings)
}
