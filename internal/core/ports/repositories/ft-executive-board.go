package ports

import "backend/internal/core/domains"

type ExecutiveBoardRepository interface {
	CreateExecutiveBoardsBatch(ExecutiveBoardList *domains.ExecutiveBoard) error
	GetAllExecutiveBoard() ([]domains.ExecutiveBoard, error)
	GetExecutiveBoardByName(name string) ([]domains.ExecutiveBoard, error)
	GetExecutiveBoardByID(executiveBoardID string) ([]domains.ExecutiveBoard, error)
	UpdateExecutiveBoard(executiveBoardID string, updatedFields map[string]interface{}) error
	DeleteExecutiveBoard(executiveBoardID string) error
}
