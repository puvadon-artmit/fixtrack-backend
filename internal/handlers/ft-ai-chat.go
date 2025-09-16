package handlers

import (
	services "backend/internal/core/ports/services"
	"context"

	"github.com/gofiber/fiber/v2"
)

type AIChatHandler struct {
	AIChatService services.AIChatService
}

func NewAIChatHandler(s services.AIChatService) *AIChatHandler {
	return &AIChatHandler{AIChatService: s}
}

func (h *AIChatHandler) AskAI(c *fiber.Ctx) error {
	type Request struct {
		Prompt string `json:"prompt"`
	}
	var req Request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request"})
	}

	resp, err := h.AIChatService.AskAI(context.Background(), req.Prompt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{
		"prompt": req.Prompt,
		"answer": resp,
	})
}
