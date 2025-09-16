package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ExecutiveBoardHandler struct {
	Service services.ExecutiveBoardService
}

func NewExecutiveBoardHandler(service services.ExecutiveBoardService) *ExecutiveBoardHandler {
	return &ExecutiveBoardHandler{Service: service}
}

func (h *ExecutiveBoardHandler) GetAllExecutiveBoardHandler(c *fiber.Ctx) error {
	ExecutiveBoard, err := h.Service.GetAllExecutiveBoardervice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(ExecutiveBoard)
}
func (h *ExecutiveBoardHandler) GetAllExecutiveBoardAdminHandler(c *fiber.Ctx) error {
	ExecutiveBoard, err := h.Service.GetAllExecutiveBoardAdminService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(ExecutiveBoard)
}

func (h *ExecutiveBoardHandler) CreateExecutiveBoard(c *fiber.Ctx) error {
	file, err := c.FormFile("ExecutiveBoardImage")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Image file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read image file",
		})
	}
	defer fileData.Close()

	imageURL, err := h.Service.UploadSignedUrlExecutiveBoardImage(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload image",
		})
	}

	age, err := strconv.Atoi(c.FormValue("Age"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid age value",
		})
	}

	shareholdingPercentage, err := strconv.ParseFloat(c.FormValue("ShareholdingPercentage"), 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid shareholding percentage value",
		})
	}

	executiveBoardResp := models.ExecutiveBoardResp{
		ExecutiveBoardID:       uuid.New().String(),
		NameExecutive:          c.FormValue("NameExecutive"),
		Position:               c.FormValue("Position"),
		AppointmentDate:        c.FormValue("AppointmentDate"),
		Age:                    age,
		EducationQualification: c.FormValue("EducationQualification"),
		TrainingHistory:        c.FormValue("TrainingHistory"),
		ShareholdingPercentage: shareholdingPercentage,
		FamilyRelations:        c.FormValue("FamilyRelations"),
		WorkExperience:         c.FormValue("WorkExperience"),
		OtherOrganizations:     c.FormValue("OtherOrganizations"),
		ImageExecutive:         imageURL,
	}

	err = h.Service.CreateExecutiveBoardService(executiveBoardResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "executive board created successfully",
	})
}

func (h *ExecutiveBoardHandler) GetExecutiveBoardByName(c *fiber.Ctx) error {
	name := c.Query("name_executive")

	executiveBoardRequests, err := h.Service.GetExecutiveBoardByNameService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(executiveBoardRequests)
}

func (h *ExecutiveBoardHandler) GetExecutiveBoardByIDHandler(c *fiber.Ctx) error {
	AppointmentDate := c.Params("executive_board_id")
	if AppointmentDate == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ executive_board_id"})
	}

	ExecutiveBoards, err := h.Service.GetExecutiveBoardByIDService(AppointmentDate)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(ExecutiveBoards)
}

func (h *ExecutiveBoardHandler) UpdateExecutiveBoardHandler(c *fiber.Ctx) error {
	ExecutiveBoardID := c.Params("executive_board_id")
	NameExecutive := c.FormValue("NameExecutive")
	Position := c.FormValue("Position")
	AppointmentDate := c.FormValue("AppointmentDate")
	Status := c.FormValue("Status")
	Age := c.FormValue("Age")
	EducationQualification := c.FormValue("EducationQualification")
	TrainingHistory := c.FormValue("TrainingHistory")
	ShareholdingPercentage := c.FormValue("ShareholdingPercentage")
	FamilyRelations := c.FormValue("FamilyRelations")
	WorkExperience := c.FormValue("WorkExperience")
	OtherOrganizations := c.FormValue("OtherOrganizations")

	Content, err := h.Service.GetExecutiveBoardByIDService(ExecutiveBoardID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if NameExecutive != "" {
		updatedFields["NameExecutive"] = NameExecutive
	}
	if Position != "" {
		updatedFields["Position"] = Position
	}
	if AppointmentDate != "" {
		updatedFields["AppointmentDate"] = AppointmentDate
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}
	if Age != "" {
		updatedFields["Age"] = Age
	}
	if EducationQualification != "" {
		updatedFields["EducationQualification"] = EducationQualification
	}
	if TrainingHistory != "" {
		updatedFields["TrainingHistory"] = TrainingHistory
	}
	if ShareholdingPercentage != "" {
		updatedFields["ShareholdingPercentage"] = ShareholdingPercentage
	}
	if FamilyRelations != "" {
		updatedFields["FamilyRelations"] = FamilyRelations
	}
	if WorkExperience != "" {
		updatedFields["WorkExperience"] = WorkExperience
	}
	if OtherOrganizations != "" {
		updatedFields["OtherOrganizations"] = OtherOrganizations
	}

	file, err := c.FormFile("ImageExecutive")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read image file",
			})
		}
		defer fileData.Close()

		if len(Content) > 0 && Content[0].ImageExecutive != "" {
			if err := h.Service.DeleteOldFile(Content[0].ImageExecutive); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old image",
				})
			}
		}

		imageURL, err := h.Service.UploadSignedUrlExecutiveBoardImage(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload image",
			})
		}
		updatedFields["ImageExecutive"] = imageURL
	}

	err = h.Service.UpdateExecutiveBoardService(ExecutiveBoardID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "executive board updated successfully",
	})
}

func (h *ExecutiveBoardHandler) DeleteExecutiveBoardHandler(c *fiber.Ctx) error {
	ExecutiveBoardID := c.Params("executive_board_id")
	if ExecutiveBoardID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ExecutiveBoardID is required",
		})
	}

	ExecutiveBoards, err := h.Service.GetExecutiveBoardByIDService(ExecutiveBoardID)
	if err != nil || len(ExecutiveBoards) == 0 {
		log.Println("Error retrieving ExecutiveBoard:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "ExecutiveBoard not found",
			"error":   "no ExecutiveBoard data",
		})
	}

	ExecutiveBoard := ExecutiveBoards[0]

	if ExecutiveBoard.ImageExecutive != "" {
		err = h.Service.DeleteOldFile(ExecutiveBoard.ImageExecutive)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.Service.DeleteExecutiveBoardService(ExecutiveBoardID)
	if err != nil {
		log.Println("Error deleting ExecutiveBoard:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete ExecutiveBoard",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "ExecutiveBoard deleted successfully",
	})
}
