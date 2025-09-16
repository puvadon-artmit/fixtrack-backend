package ports

import "backend/internal/core/domains"

type LatestNewsRepository interface {
	CreateLatestNews(LatestNews *domains.LatestNews) error
	GetAllLatestNews() ([]domains.LatestNews, error)
	GetLatestNewByID(latestNewsID string) ([]domains.LatestNews, error)
	UpdateLatestNew(latestNewsID string, updatedFields map[string]interface{}) error
	DeleteLatestNews(LatestNewsID string) error
}
