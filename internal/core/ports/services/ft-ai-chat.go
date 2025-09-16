package ports

import "context"

type AIChatService interface {
	AskAI(ctx context.Context, prompt string) (string, error)
}
