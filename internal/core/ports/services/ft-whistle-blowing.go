package ports

import (
	"backend/internal/core/models"
	"io"
)

type WhistleBlowingServices interface {
	CreateWhistleBlowingService(req models.WhistleBlowingResp) error
	GetAllWhistleBlowingService() ([]models.WhistleBlowingReq, error)
	UploadSignedUrlWhistleBlowing(fileName string, file io.Reader) (string, error)
}
