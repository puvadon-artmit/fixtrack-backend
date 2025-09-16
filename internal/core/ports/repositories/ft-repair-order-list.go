package ports

import "backend/internal/core/domains"

type RepairOrderListRepository interface {
	CreateRepairRequest(repairRequest *domains.RepairRequest) error
	CreateStatusChange(statusChange *domains.StatusChange) error
	CreateAttachment(attachment *domains.Attachment) error
	GetRepairRequestByID(requestID string) (*domains.RepairRequest, error)
	UpdateRepairRequest(requestID string, updatedFields map[string]interface{}) error
	DeleteRepairRequest(requestID string) error
	GetAllRepairRequest() ([]domains.RepairRequest, error)
	GetRepairRequestByCustomerID(customerID string) (*domains.RepairRequest, error)
	GetRepairRequestWithDetails(customerID string) (*domains.RepairRequest, error)
}
