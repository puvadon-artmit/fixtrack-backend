package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CompanyVideoHandler struct {
	Service services.CompanyVideoService
}

func NewCompanyVideoHandler(service services.CompanyVideoService) *CompanyVideoHandler {
	return &CompanyVideoHandler{Service: service}
}

func (h *CompanyVideoHandler) CreateCompanyVideoHandler2(c *fiber.Ctx) error {
	var req models.CompanyVideoResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateCompanyVideoService(req)
	if err != nil {
		log.Println("Error creating company video:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create company video",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "company video successfully created",
	})
}

// func (h *CompanyVideoHandler) CreateCompanyVideosHandler(c *fiber.Ctx) error {
// 	var req models.CompanyVideoResp

// 	if err := c.BodyParser(&req); err != nil {
// 		log.Println("Invalid request payload:", err)
// 		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid request data",
// 		})
// 	}

// 	err := h.Service.CreateCompanyVideoService(req)
// 	if err != nil {
// 		log.Println("Error creating company video:", err)
// 		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Failed to create CompanyVideo",
// 		})
// 	}

// 	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
// 		"message": "company video created successfully",
// 	})
// }

func (h *CompanyVideoHandler) GetAllCompanyVideoHandler(c *fiber.Ctx) error {
	CompanyVideo, err := h.Service.GetAllCompanyVideoservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(CompanyVideo)
}

func (h *CompanyVideoHandler) GetAllCompanyVideoAdminHandler(c *fiber.Ctx) error {
	CompanyVideo, err := h.Service.GetAllCompanyVideoAdminservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(CompanyVideo)
}

func (h *CompanyVideoHandler) GetCompanyVideoByIDHandler(c *fiber.Ctx) error {
	CompanyVideoType := c.Params("company_video_id")
	if CompanyVideoType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ company_video_id"})
	}

	CompanyVideos, err := h.Service.GetCompanyVideoByIDService(CompanyVideoType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(CompanyVideos)
}

func (h *CompanyVideoHandler) GetCompanyVideoByTypeCompanyVideoHandler(c *fiber.Ctx) error {
	name := c.Query("company_video_type")

	CompanyVideoRequests, err := h.Service.GetCompanyVideoByCompanyVideoTypeService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompanyVideoRequests)
}

func (h *CompanyVideoHandler) CreateCompanyVideosHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("CoverVideo")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "CompanyVideo file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read CompanyVideo file",
		})
	}
	defer fileData.Close()

	CompanyVideoURL, err := h.Service.UploadSignedUrlCoverVideo(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload CompanyVideo",
		})
	}

	CompanyVideoResp := models.CompanyVideoResp{
		CompanyVideoID:   uuid.New().String(),
		CompanyVideoName: c.FormValue("CompanyVideoName"),
		CompanyVideoType: c.FormValue("CompanyVideoType"),
		VideoLink:        c.FormValue("VideoLink"),
		CoverVideo:       CompanyVideoURL,
	}

	err = h.Service.CreateCompanyVideoService(CompanyVideoResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "company-video board created successfully",
	})
}

func (h *CompanyVideoHandler) UpdateCompanyVideoHandler(c *fiber.Ctx) error {
	CompanyVideoID := c.Params("company_video_id")
	CompanyVideoName := c.FormValue("CompanyVideoName")
	CompanyVideoDetail := c.FormValue("CompanyVideoDetail")
	CompanyVideoType := c.FormValue("CompanyVideoType")
	Status := c.FormValue("Status")

	Content, err := h.Service.GetCompanyVideoByIDService(CompanyVideoID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if CompanyVideoName != "" {
		updatedFields["CompanyVideoName"] = CompanyVideoName
	}
	if CompanyVideoDetail != "" {
		updatedFields["CompanyVideoDetail"] = CompanyVideoDetail
	}
	if CompanyVideoType != "" {
		updatedFields["CompanyVideoType"] = CompanyVideoType
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}

	file, err := c.FormFile("CoverVideo")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		if len(Content) > 0 && Content[0].CoverVideo != "" {
			if err := h.Service.DeleteOldImage(Content[0].CoverVideo); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old image",
				})
			}
		}

		imageURL, err := h.Service.UploadSignedUrlImage("CoverVideo", file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
		updatedFields["CoverVideo"] = imageURL
	}

	err = h.Service.UpdateCompanyVideoService(CompanyVideoID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "company video updated successfully",
	})
}

func (h *CompanyVideoHandler) DeleteCompanyVideoHandler(c *fiber.Ctx) error {
	CompanyVideoID := c.Params("company_video_id")
	if CompanyVideoID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "CompanyVideoID is required",
		})
	}

	CompanyVideos, err := h.Service.GetCompanyVideoByIDService(CompanyVideoID)
	if err != nil || len(CompanyVideos) == 0 {
		log.Println("Error retrieving CompanyVideo:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "CompanyVideo not found",
			"error":   "no CompanyVideo data",
		})
	}

	CompanyVideo := CompanyVideos[0]

	if CompanyVideo.CoverVideo != "" {
		err = h.Service.DeleteOldImage(CompanyVideo.CoverVideo)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.Service.DeleteCompanyVideoService(CompanyVideoID)
	if err != nil {
		log.Println("Error deleting CompanyVideo:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete CompanyVideo",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "CompanyVideo deleted successfully",
	})
}
