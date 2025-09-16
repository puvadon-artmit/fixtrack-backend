package ports

import "backend/internal/core/domains"

type MilestoneRepository interface {
	CreateMilestone(milestone *domains.Milestone) error
	GetAllMilestone() ([]domains.Milestone, error)
	GetMilestoneByID(milestoneID string) ([]domains.Milestone, error)
	UpdateMilestone(milestoneID string, updatedFields map[string]interface{}) error
	DeleteMilestone(milestoneID string) error
}
