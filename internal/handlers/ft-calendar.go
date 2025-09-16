package handlers

import (
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"log"

	"github.com/gofiber/fiber/v2"
)

type CalendarHandler struct {
	Service services.CalendarService
}

func NewCalendarHandler(service services.CalendarService) *CalendarHandler {
	return &CalendarHandler{Service: service}
}

func (h *CalendarHandler) CreateCalendarHandler2(c *fiber.Ctx) error {
	var req models.CalendarResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}
	err := h.Service.CreateCalendarService(req)
	if err != nil {
		log.Println("Error creating Calendar:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Calendar",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Calendar successfully created",
	})
}

func (h *CalendarHandler) CreateCalendarsHandler(c *fiber.Ctx) error {
	var req models.CalendarResp

	if err := c.BodyParser(&req); err != nil {
		log.Println("Invalid request payload:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request data",
		})
	}

	err := h.Service.CreateCalendarService(req)
	if err != nil {
		log.Println("Error creating Calendar:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create Calendar",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Calendar created successfully",
	})
}

func (h *CalendarHandler) GetAllCalendarHandler(c *fiber.Ctx) error {
	Calendar, err := h.Service.GetAllCalendarservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(Calendar)
}

func (h *CalendarHandler) GetAllCalendarAdminserHandler(c *fiber.Ctx) error {
	Calendar, err := h.Service.GetAllCalendarAdminservice()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(Calendar)
}

func (h *CalendarHandler) GetCalendarByTypeCalendarHandler(c *fiber.Ctx) error {
	name := c.Query("type_Calendar")

	CalendarRequests, err := h.Service.GetCalendarByDateService(name)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(CalendarRequests)
}

func (h *CalendarHandler) GetCalendarByIDHandler(c *fiber.Ctx) error {
	calendarID := c.Params("calendar_id")
	if calendarID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ calendar_id"})
	}

	companyContents, err := h.Service.GetCalendarByIDService(calendarID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(companyContents)
}

func (h *CalendarHandler) UpdateCalendarHandler(c *fiber.Ctx) error {
	CalendarID := c.Params("calendar_id")
	if CalendarID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Job position ID is required",
		})
	}

	var updatedFields map[string]interface{}
	if err := c.BodyParser(&updatedFields); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid input",
		})
	}

	err := h.Service.UpdateCalendarService(CalendarID, updatedFields)
	if err != nil {
		log.Printf("Error updating job position: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to update job position",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Job position updated successfully",
	})
}

func (h *CalendarHandler) DeleteCalendarHandler(c *fiber.Ctx) error {
	CalendarID := c.Params("calendar_id")
	if CalendarID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "CalendarID is required",
		})
	}

	Calendars, err := h.Service.GetCalendarByIDService(CalendarID)
	if err != nil || len(Calendars) == 0 {
		log.Println("Error retrieving Calendar:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "Calendar not found",
			"error":   "no Calendar data",
		})
	}
	err = h.Service.DeleteCalendarService(CalendarID)
	if err != nil {
		log.Println("Error deleting Calendar:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete Calendar",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "Calendar deleted successfully",
	})
}
