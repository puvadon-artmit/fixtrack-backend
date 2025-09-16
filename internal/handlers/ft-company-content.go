package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"log"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CompanyContentHandler struct {
	CompanyContentService services.CompanyContentService
}

func NewCompanyContentHandler(service services.CompanyContentService) *CompanyContentHandler {
	return &CompanyContentHandler{
		CompanyContentService: service,
	}
}

// func (h *CompanyContentHandler) CreateCompanyContentHandler(c *fiber.Ctx) error {
// 	var req models.CompanyContentResp

// 	if err := c.BodyParser(&req); err != nil {
// 		logs.Error("Failed to parse request body", zap.Error(err))
// 		return c.Status(http.StatusBadRequest).JSON(fiber.Map{
// 			"error": "Invalid request body",
// 		})
// 	}

// 	err := h.CompanyContentService.CreateCompanyContentService(req)
// 	if err != nil {
// 		logs.Error("Failed to create company content", zap.Error(err))
// 		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
// 			"error": "Unable to create company content",
// 		})
// 	}

// 	return c.Status(http.StatusCreated).JSON(fiber.Map{
// 		"message": "Company content created successfully",
// 	})
// }

func (h *CompanyContentHandler) GetAllCompanyContent(c *fiber.Ctx) error {
	companyContentRequests, err := h.CompanyContentService.GetAllCompanyContentService()
	if err != nil {
		logs.Error(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "ไม่สามารถดึงข้อมูล CompanyContent ได้",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(companyContentRequests)
}

func (h *CompanyContentHandler) DeleteContentImageHandler(c *fiber.Ctx) error {
	contentImageID := c.Params("company_content_id")

	if err := h.CompanyContentService.DeleteContentImageService(contentImageID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Content image deleted successfully",
	})
}

func (h *CompanyContentHandler) CreateCompanyContentHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("CompanyContentImage")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "CompanyContent file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read CompanyContent file",
		})
	}
	defer fileData.Close()

	imageURL, err := h.CompanyContentService.UploadSignedUrlImage("CompanyContentImage", file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload CompanyContent image",
		})
	}

	companyContentResp := models.CompanyContentResp{
		CompanyContentID:     uuid.New().String(),
		CompanyContentName:   c.FormValue("CompanyContentName"),
		CompanyContentDetail: c.FormValue("CompanyContentDetail"),
		CompanyContentType:   c.FormValue("CompanyContentType"),
		LinkURL:              c.FormValue("LinkURL"),
		DisplayConditions:    c.FormValue("DisplayConditions"),
		CompanyContentImage:  imageURL,
	}

	form, err := c.MultipartForm()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to parse multipart form",
		})
	}

	contentImageFiles := form.File["ContentImages"]
	var contentImages []models.ContentImageResp

	for _, contentImageFile := range contentImageFiles {
		fileData, err := contentImageFile.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read content image file",
			})
		}
		defer fileData.Close()

		imageURL, err := h.CompanyContentService.UploadSignedUrlImage("ContentImages", contentImageFile.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload content image",
			})
		}

		contentImages = append(contentImages, models.ContentImageResp{
			ContentImageID:   uuid.New().String(),
			CompanyContentID: companyContentResp.CompanyContentID,
			ImageURL:         imageURL,
		})
	}

	companyContentResp.ContentImages = contentImages

	err = h.CompanyContentService.CreateCompanyContentService(companyContentResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create company content",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Company content board created successfully",
	})
}

func (h *CompanyContentHandler) GetCompanyContentByCompanyContentTypeHandler(c *fiber.Ctx) error {
	companyContentType := c.Query("company_content_type")
	if companyContentType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ company_content_type"})
	}

	companyContents, err := h.CompanyContentService.GetCompanyContentByCompanyContentTypeService(companyContentType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *CompanyContentHandler) GetCompanyContentByIDHandler(c *fiber.Ctx) error {
	companyContentType := c.Params("company_content_id")
	if companyContentType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ company_content_type"})
	}

	companyContents, err := h.CompanyContentService.GetCompanyContentByIDService(companyContentType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *CompanyContentHandler) DeleteCompanyContentHandler(c *fiber.Ctx) error {
	CompanyContentID := c.Params("company_content_id")
	if CompanyContentID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "CompanyContentID is required",
		})
	}

	CompanyContents, err := h.CompanyContentService.GetCompanyContentByIDService(CompanyContentID)
	if err != nil || len(CompanyContents) == 0 {
		log.Println("Error retrieving CompanyContent:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "CompanyContent not found",
			"error":   "no CompanyContent data",
		})
	}

	CompanyContent := CompanyContents[0]

	if CompanyContent.CompanyContentImage != "" {
		err = h.CompanyContentService.DeleteOldImage(CompanyContent.CompanyContentImage)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.CompanyContentService.DeleteCompanyContentService(CompanyContentID)
	if err != nil {
		log.Println("Error deleting CompanyContent:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete CompanyContent",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "CompanyContent deleted successfully",
	})
}

func (h *CompanyContentHandler) GetCompanyContentByLinkURLHandler(c *fiber.Ctx) error {
	companyContentType := c.Query("link_url")
	if companyContentType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ link_url"})
	}

	companyContents, err := h.CompanyContentService.GetCompanyContentByLinkURLService(companyContentType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *CompanyContentHandler) UpdateContentHandler(c *fiber.Ctx) error {
	CompanyContentID := c.Params("company_content_id")
	CompanyContentName := c.FormValue("CompanyContentName")
	CompanyContentDetail := c.FormValue("CompanyContentDetail")
	CompanyContentType := c.FormValue("CompanyContentType")
	DisplayConditions := c.FormValue("DisplayConditions")
	LinkURL := c.FormValue("LinkURL")
	Status := c.FormValue("Status")

	Content, err := h.CompanyContentService.GetCompanyContentByIDService(CompanyContentID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if CompanyContentName != "" {
		updatedFields["CompanyContentName"] = CompanyContentName
	}
	if CompanyContentDetail != "" {
		updatedFields["CompanyContentDetail"] = CompanyContentDetail
	}
	if CompanyContentType != "" {
		updatedFields["CompanyContentType"] = CompanyContentType
	}
	if DisplayConditions != "" {
		updatedFields["DisplayConditions"] = DisplayConditions
	}
	if LinkURL != "" {
		updatedFields["LinkURL"] = LinkURL
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}

	// อัปโหลดและอัปเดตรูป CompanyContentImage ถ้ามี
	file, err := c.FormFile("CompanyContentImage")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		if len(Content) > 0 && Content[0].CompanyContentImage != "" {
			if err := h.CompanyContentService.DeleteOldImage(Content[0].CompanyContentImage); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old image",
				})
			}
		}

		imageURL, err := h.CompanyContentService.UploadSignedUrlImage("CompanyContentImage", file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
		updatedFields["CompanyContentImage"] = imageURL
	}

	// อัปเดต ContentImages ถ้ามี
	form, err := c.MultipartForm()
	if err == nil {
		contentImageFiles := form.File["ContentImages"]
		var contentImages []models.ContentImageResp

		for _, contentImageFile := range contentImageFiles {
			fileData, err := contentImageFile.Open()
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to read content image file",
				})
			}
			defer fileData.Close()

			imageURL, err := h.CompanyContentService.UploadSignedUrlImage("ContentImages", contentImageFile.Filename, fileData)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to upload content image",
				})
			}

			contentImages = append(contentImages, models.ContentImageResp{
				ContentImageID:   uuid.New().String(),
				CompanyContentID: CompanyContentID,
				ImageURL:         imageURL,
			})
		}

		updatedFields["ContentImages"] = contentImages
	}

	// อัปเดตข้อมูล
	err = h.CompanyContentService.UpdateCompanyContentService(CompanyContentID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Company content updated successfully",
	})
}

func (h *CompanyContentHandler) CreateContentImageNewHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("ImageURL")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ContentImageNews file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read ContentImageNews file",
		})
	}
	defer fileData.Close()

	imageURL, err := h.CompanyContentService.UploadSignedUrlImage("ContentImageNews", file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload ContentImageNews image",
		})
	}

	companyContentResp := models.ContentImageNewsResp{
		ContentImageNewsID: uuid.New().String(),
		ImageURL:           imageURL,
	}

	err = h.CompanyContentService.CreateContentImageNewService(companyContentResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create content image news",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "content image news created successfully",
	})
}

func (h *CompanyContentHandler) GetAllContentImageNewHandler(c *fiber.Ctx) error {
	companyContentRequests, err := h.CompanyContentService.GetAllContentImageNewService()
	if err != nil {
		logs.Error(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "ไม่สามารถดึงข้อมูล ContentImageNews ได้",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(companyContentRequests)
}
