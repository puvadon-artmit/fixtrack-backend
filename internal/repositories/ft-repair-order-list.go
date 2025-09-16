package repositories

import (
	"backend/internal/core/domains"
	"fmt"

	"gorm.io/gorm"
)

type RepairOrderListRepositoryDB struct {
	db *gorm.DB
}

func NewRepairOrderListRepositoryDB(db *gorm.DB) RepairOrderListRepositoryDB {
	// if err := db.AutoMigrate(&domains.RepairRequest{}, &domains.StatusChange{}, &domains.Attachment{}); err != nil {
	// 	fmt.Printf("failed to auto migrate: %v", err)
	// }
	return RepairOrderListRepositoryDB{db: db}
}

func (r RepairOrderListRepositoryDB) CreateRepairRequest(repairRequest *domains.RepairRequest) error {
	if err := r.db.Create(&repairRequest).Error; err != nil {
		return err
	}
	return nil
}

func (r RepairOrderListRepositoryDB) CreateStatusChange(statusChange *domains.StatusChange) error {
	if err := r.db.Create(&statusChange).Error; err != nil {
		return err
	}
	return nil
}

func (r RepairOrderListRepositoryDB) CreateAttachment(attachment *domains.Attachment) error {
	if err := r.db.Create(&attachment).Error; err != nil {
		return err
	}
	return nil
}

func (r RepairOrderListRepositoryDB) GetRepairRequestByID(requestID string) (*domains.RepairRequest, error) {
	var repairRequest domains.RepairRequest
	if err := r.db.First(&repairRequest, "request_id = ?", requestID).Error; err != nil {
		return nil, err
	}
	return &repairRequest, nil
}

func (r RepairOrderListRepositoryDB) UpdateRepairRequest(requestID string, updatedFields map[string]interface{}) error {
	var repairRequest domains.RepairRequest
	if err := r.db.First(&repairRequest, "request_id = ?", requestID).Error; err != nil {
		return err
	}

	if err := r.db.Model(&repairRequest).Updates(updatedFields).Error; err != nil {
		return err
	}

	return nil
}

func (r RepairOrderListRepositoryDB) DeleteRepairRequest(requestID string) error {
	var repairRequest domains.RepairRequest
	if err := r.db.First(&repairRequest, "request_id = ?", requestID).Error; err != nil {
		return err
	}

	if err := r.db.Delete(&repairRequest).Error; err != nil {
		return err
	}

	return nil
}

func (r RepairOrderListRepositoryDB) GetAllRepairRequest() ([]domains.RepairRequest, error) {
	var repairRequests []domains.RepairRequest
	tx := r.db.Find(&repairRequests)
	if tx.Error != nil {
		return nil, tx.Error
	}
	return repairRequests, nil
}

func (r RepairOrderListRepositoryDB) GetRepairRequestByCustomerID(customerID string) (*domains.RepairRequest, error) {
	var repairRequest domains.RepairRequest
	if err := r.db.Where("customer_id = ?", customerID).Find(&repairRequest).Error; err != nil {
		return nil, err
	}

	if len(repairRequest.RequestID) == 0 {
		return nil, fmt.Errorf("no repair request found for customer ID: %s", customerID)
	}

	return &repairRequest, nil
}

func (r RepairOrderListRepositoryDB) GetRepairRequestWithDetails(customerID string) (*domains.RepairRequest, error) {
	var repairRequest domains.RepairRequest
	err := r.db.
		Preload("Customer").
		Preload("StatusHistory").
		Preload("Attachments").
		Where("customer_id = ?", customerID).
		First(&repairRequest).Error

	if err != nil {
		return nil, err
	}

	return &repairRequest, nil
}
