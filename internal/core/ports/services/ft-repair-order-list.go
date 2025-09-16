package ports

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
)

type RepairOrderListService interface {
	CreateRepairRequestService(repairRequest models.RepairRequestResp) error
	CreateStatusChangeService(statusChange models.StatusChangeResp) error
	CreateAttachmentService(attachment models.AttachmentResp) error
	GetRepairRequestWithDetailsService(customerID string) (*domains.RepairRequest, error)
}
