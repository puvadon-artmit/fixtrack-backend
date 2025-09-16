package ports

import (
	"backend/internal/core/models"
	"io"
)

type BoardMeetService interface {
	CreateBoardMeetService(req models.BoardMeetResp) error
	GetAllBoardMeetservice() ([]models.BoardMeettReq, error)
	UploadSignedUrlBoardMeet(fileName string, file io.Reader) (string, error)
	GetBoardMeetByTypeBoardMeetService(typeBoardMeet string) ([]models.BoardMeettReq, error)
	UpdateBoardMeetService(boardMeetID string, updatedFields map[string]interface{}) error
	GetBoardMeetByIDService(boardMeetID string) ([]models.BoardMeetAdminReq, error)
	GetAllBoardMeetAdminService() ([]models.BoardMeetAdminReq, error)
	DeleteOldfile(fileURL string) error
	DeleteBoardMeetService(BoardMeetID string) error
}
