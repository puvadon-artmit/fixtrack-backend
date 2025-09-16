package ports

import "backend/internal/core/domains"

type BoardMeetRepository interface {
	CreateBoardMeet(BoardMeet *domains.BoardMeet) error
	GetAllBoardMeet() ([]domains.BoardMeet, error)
	GetBoardMeetByTypeBoardMeet(typeBoardMeet string) ([]domains.BoardMeet, error)
	GetBoardMeetByID(boardMeetID string) ([]domains.BoardMeet, error)
	UpdateBoardMeet(boardMeetID string, updatedFields map[string]interface{}) error
	DeleteBoardMeet(boardMeetID string) error
}
