package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type CompanyNewsHandler struct {
	CompanyNewsrv services.CompanyNewservice
}

func NewCompanyNewsHandler(insSrv services.CompanyNewservice) *CompanyNewsHandler {
	return &CompanyNewsHandler{CompanyNewsrv: insSrv}
}

func (h *CompanyNewsHandler) GetAllInsuranceCompanies(c *fiber.Ctx) error {
	insuranceCompanies, err := h.CompanyNewsrv.GetAllInsuranceCompanies()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve insurance companies",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *CompanyNewsHandler) GetAllCompanyNewsAdminHandler(c *fiber.Ctx) error {
	insuranceCompanies, err := h.CompanyNewsrv.GetAllCompanyNewsAdmin()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to retrieve getAll CompanyNews admin",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *CompanyNewsHandler) UpdateCompanyNewsHandler(c *fiber.Ctx) error {
	CompanyNewsID := c.Params("id") // รับ CompanyNewsID จากพารามิเตอร์ URL

	// รับชื่อบทความใหม่จาก form-data
	CompanyNewsName := c.FormValue("CompanyNewsName")
	CompanyNewstatus := c.FormValue("Status")
	CompanyNewsType := c.FormValue("CompanyNewsType")

	// ดึงข้อมูลบทความปัจจุบันเพื่อตรวจสอบ URL ของรูปภาพเก่า
	CompanyNews, err := h.CompanyNewsrv.GetCompanyNewsByID(CompanyNewsID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve CompanyNews",
		})
	}

	// เตรียม map สำหรับเก็บฟิลด์ที่ต้องการอัปเดต
	updatedFields := map[string]interface{}{}
	if CompanyNewsName != "" {
		updatedFields["CompanyNews_name"] = CompanyNewsName
	}
	if CompanyNewstatus != "" {
		updatedFields["status"] = CompanyNewstatus
	}
	if CompanyNewsType != "" {
		updatedFields["CompanyNews_type"] = CompanyNewsType
	}

	// ตรวจสอบว่ามีการส่งไฟล์รูปภาพใหม่เข้ามาหรือไม่
	file, err := c.FormFile("CompanyNewsImage")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		// ลบรูปเก่าออกจาก S3 ถ้ามี
		if CompanyNews.CompanyNewsImage != "" {
			if err := h.CompanyNewsrv.DeleteOldImage(CompanyNews.CompanyNewsImage); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old image",
				})
			}
		}

		// อัปโหลดรูปใหม่ไปยัง S3
		imageURL, err := h.CompanyNewsrv.UploadSignedUrlCompanyNewsFile(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
		updatedFields["CompanyNews_image"] = imageURL
	}

	// อัปเดตบทความในฐานข้อมูลโดยตรง
	if err := h.CompanyNewsrv.UpdateCompanyNews(CompanyNewsID, updatedFields); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "CompanyNews updated successfully",
	})
}

func (h *CompanyNewsHandler) CreateCompanyNews(c *fiber.Ctx) error {
	var CompanyNewsImage, DocumentLink string

	// ตรวจสอบว่าอัปโหลด CompanyNewsImage มาหรือไม่
	file, err := c.FormFile("CompanyNewsImage")
	if err == nil { // ถ้ามีไฟล์ ให้ทำการอัปโหลด
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read CompanyNewsImage file",
			})
		}
		defer fileData.Close()

		CompanyNewsImage, err = h.CompanyNewsrv.UploadSignedUrlCompanyNewsFile(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload CompanyNewsImage",
			})
		}
	}

	// ตรวจสอบว่าอัปโหลด DocumentLink มาหรือไม่
	file, err = c.FormFile("DocumentLink")
	if err == nil { // ถ้ามีไฟล์ ให้ทำการอัปโหลด
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read DocumentLink file",
			})
		}
		defer fileData.Close()

		DocumentLink, err = h.CompanyNewsrv.UploadSignedUrlCompanyNewsFile(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload DocumentLink",
			})
		}
	}

	// สร้างข้อมูล CompanyNews
	CompanyNewsReq := models.CompanyNewsResp{
		CompanyNewsID:    uuid.New().String(),
		CompanyNewsName:  c.FormValue("CompanyNewsName"),
		CompanyNewsType:  c.FormValue("CompanyNewsType"),
		DocumentLink:     DocumentLink,     // ถ้าไม่มีไฟล์จะเป็นค่าว่าง
		CompanyNewsImage: CompanyNewsImage, // ถ้าไม่มีไฟล์จะเป็นค่าว่าง
	}

	// บันทึกข้อมูลลงฐานข้อมูล
	err = h.CompanyNewsrv.CreateCompanyNews(CompanyNewsReq)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create company news",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Company news created successfully",
	})
}

func (h *CompanyNewsHandler) GetCompanyNewsByTypeHandler(c *fiber.Ctx) error {
	CompanyNewsType := c.Query("type")
	pageStr := c.Query("page", "1")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid page number",
		})
	}

	CompanyNews, err := h.CompanyNewsrv.GetCompanyNewsByType(CompanyNewsType, page)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompanyNews)
}

func (h *CompanyNewsHandler) GetCompanyNewsByCompanyNewsTypeHandler(c *fiber.Ctx) error {
	CompanyNewsType := c.Query("company_news_type")

	CompanyNews, err := h.CompanyNewsrv.GetCompanyNewsByCompanyNewsTypeService(CompanyNewsType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompanyNews)
}

func (h *CompanyNewsHandler) CountCompanyNewsByTypeHandler(c *fiber.Ctx) error {
	CompanyNewsType := c.Query("type")
	if CompanyNewsType == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "missing CompanyNews type",
		})
	}

	count, err := h.CompanyNewsrv.CountCompanyNewsByType(CompanyNewsType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"count": count,
	})

}

func (h *CompanyNewsHandler) GetCompanyNewByNameHandler(c *fiber.Ctx) error {
	CompanyNewsName := c.Query("company_news_name")

	CompanyNews, err := h.CompanyNewsrv.GetCompanyNewsByNameService(CompanyNewsName)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompanyNews)
}

func (h *CompanyNewsHandler) GetCompanyNewsByNameAndTypeHandler(c *fiber.Ctx) error {
	CompanyNewsName := c.Query("company_news_name")
	CompanyNewsType := c.Query("company_news_type")

	CompanyNews, err := h.CompanyNewsrv.GetCompanyNewsByNameAndTypeService(CompanyNewsName, CompanyNewsType)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(CompanyNews)
}

func (h *CompanyNewsHandler) GetCompanyNewsByIDHandler(c *fiber.Ctx) error {
	CompanyNewsID := c.Params("id")

	CompanyNews, err := h.CompanyNewsrv.GetCompanyNewsByID(CompanyNewsID)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(fiber.StatusOK).JSON(CompanyNews)
}

func (h *CompanyNewsHandler) GetCompanyNewsConfigNamesHandler(c *fiber.Ctx) error {
	CompanyNewsConfigNames, err := h.CompanyNewsrv.GetCompanyNewsConfigNames()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status": "error",
			"data":   "Failed to get CompanyNews config names",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status":          "success",
		"CompanyNewsType": CompanyNewsConfigNames,
	})
}
