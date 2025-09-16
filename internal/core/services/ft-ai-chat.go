package services

import (
	"context"
	"errors"

	repositorieports "backend/internal/core/ports/repositories"
	serviceports "backend/internal/core/ports/services"

	"github.com/spf13/viper"
	"google.golang.org/genai"
)

type AIChatService struct {
	BoardMeetRepo repositorieports.BoardMeetRepository
}

func NewAIChatService(BoardMeetRepo repositorieports.BoardMeetRepository) serviceports.AIChatService {
	return &AIChatService{
		BoardMeetRepo: BoardMeetRepo,
	}
}

func (s *AIChatService) AskAI(ctx context.Context, prompt string) (string, error) {
	apiKey := viper.GetString("ai_key.chat_key")
	if apiKey == "" {
		return "", errors.New("missing GENAI_API_KEY environment variable")
	}

	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return "", err
	}

	resp, err := client.Models.GenerateContent(ctx,
		"gemini-1.5-flash",
		genai.Text(prompt),
		nil,
	)
	if err != nil {
		return "", err
	}

	text := resp.Text()

	return text, nil
}
