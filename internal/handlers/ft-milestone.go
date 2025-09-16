package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"
	"sort"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type MilestoneHandler struct {
	MilestoneSrv services.MilestoneService
}

func NewMilestoneHandler(milestoneSrv services.MilestoneService) *MilestoneHandler {
	return &MilestoneHandler{MilestoneSrv: milestoneSrv}
}

func (h *MilestoneHandler) GetAllMilestonesHandler(c *fiber.Ctx) error {
	// สมมุติว่าได้ข้อมูล milestone จาก Service
	milestones, err := h.MilestoneSrv.GetAllService()
	if err != nil {
		log.Println("Error fetching milestones:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch milestone data",
		})
	}

	groupedByYear := make(map[int][]models.MilestoneReq)

	for _, milestone := range milestones {
		groupedByYear[milestone.Year] = append(groupedByYear[milestone.Year], milestone)
	}

	var result []map[string]interface{}
	for year, milestonesInYear := range groupedByYear {
		sort.Slice(milestonesInYear, func(i, j int) bool {
			return getMonthOrder(milestonesInYear[i].Month) < getMonthOrder(milestonesInYear[j].Month)
		})

		latestMilestone := milestonesInYear[len(milestonesInYear)-1]
		result = append(result, map[string]interface{}{
			"year":            year,
			"milestone_image": latestMilestone.MilestoneImage,
			"months":          milestonesInYear,
		})
	}

	return c.JSON(result)
}

func getMonthOrder(month string) int {
	monthOrder := map[string]int{
		"มกราคม":     1,
		"กุมภาพันธ์": 2,
		"มีนาคม":     3,
		"เมษายน":     4,
		"พฤษภาคม":    5,
		"มิถุนายน":   6,
		"กรกฎาคม":    7,
		"สิงหาคม":    8,
		"กันยายน":    9,
		"ตุลาคม":     10,
		"พฤศจิกายน":  11,
		"ธันวาคม":    12,
	}

	return monthOrder[month]
}

func (h *MilestoneHandler) GetAllAdminMilestonesHandler(c *fiber.Ctx) error {
	milestones, err := h.MilestoneSrv.GetAllAdminService()
	if err != nil {
		log.Println("Error fetching milestones:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch milestone data",
		})
	}
	return c.JSON(milestones)
}

func (h *MilestoneHandler) GetMilestoneByIDHandler(c *fiber.Ctx) error {
	MilestoneID := c.Params("milestone_id")
	if MilestoneID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ milestone_id"})
	}

	companyContents, err := h.MilestoneSrv.GetMilestoneByIDService(MilestoneID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *MilestoneHandler) CreateMilestoneHandler(c *fiber.Ctx) error {
	var DocumentURL string

	file, err := c.FormFile("MilestoneImage")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		DocumentURL, err = h.MilestoneSrv.UploadSignedUrlMilestoneImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
	} else {
		DocumentURL = ""
	}

	year, err := strconv.Atoi(c.FormValue("Year"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid year format",
		})
	}

	MilestoneBoardResp := models.MilestoneResp{
		MilestoneID:    uuid.New().String(),
		Month:          c.FormValue("Month"),
		Year:           year,
		Detail:         c.FormValue("Detail"),
		MilestoneImage: DocumentURL,
		Status:         c.FormValue("Status"),
		CreatedAt:      time.Now(),
	}

	err = h.MilestoneSrv.CreateMilestoneService(MilestoneBoardResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create Milestone board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Milestone board created successfully",
	})
}

func (h *MilestoneHandler) UpdateLatestNewHandler(c *fiber.Ctx) error {
	MilestoneID := c.Params("milestone_id")

	Month := c.FormValue("Month")
	Year := c.FormValue("Year")
	Status := c.FormValue("Status")
	Detail := c.FormValue("Detail")

	Content, err := h.MilestoneSrv.GetMilestoneByIDService(MilestoneID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if Month != "" {
		updatedFields["Month"] = Month
	}
	if Year != "" {
		updatedFields["Year"] = Year
	}

	if Status != "" {
		updatedFields["Status"] = Status
	}
	if Detail != "" {
		updatedFields["Detail"] = Detail
	}

	file, err := c.FormFile("MilestoneImage")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read file",
			})
		}
		defer fileData.Close()

		if len(Content) > 0 && Content[0].MilestoneImage != "" {
			if err := h.MilestoneSrv.DeleteOldImage(Content[0].MilestoneImage); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.MilestoneSrv.UploadSignedUrlMilestoneImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["MilestoneImage"] = imageURL
	}

	err = h.MilestoneSrv.UpdateMilestoneervice(MilestoneID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "latest new updated successfully",
	})
}

func (h *MilestoneHandler) DeleteMilestoneHandler(c *fiber.Ctx) error {
	milestoneID := c.Params("milestone_id")
	if milestoneID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "milestoneID is required",
		})
	}

	milestones, err := h.MilestoneSrv.GetMilestoneByIDService(milestoneID)
	if err != nil || len(milestones) == 0 {
		log.Println("Error retrieving milestone:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Milestone not found",
			"error":   "no milestone data",
		})
	}

	milestone := milestones[0]

	if milestone.MilestoneImage != "" {
		err = h.MilestoneSrv.DeleteOldImage(milestone.MilestoneImage)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	// ลบ Milestone
	err = h.MilestoneSrv.DeleteMilestone(milestoneID)
	if err != nil {
		log.Println("Error deleting milestone:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete milestone",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Milestone deleted successfully",
	})
}
