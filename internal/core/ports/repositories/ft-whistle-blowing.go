package ports

import "backend/internal/core/domains"

type WhistleBlowingRepository interface {
	CreateWhistleBlowing(WhistleBlowing *domains.WhistleBlowing) error
	GetAllWhistleBlowing() ([]domains.WhistleBlowing, error)
}
