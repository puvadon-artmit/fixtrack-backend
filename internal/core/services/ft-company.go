package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	repositorieports "backend/internal/core/ports/repositories"
	serviceports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type CompanyService struct {
	CompanyRepo repositorieports.CompanyRepository
}

func NewCompanyService(CompanyRepo repositorieports.CompanyRepository) serviceports.CompanyService {
	if CompanyRepo == nil {
		return nil
	}
	return &CompanyService{
		CompanyRepo: CompanyRepo,
	}
}

func (s *CompanyService) CreateCompanyService(reqs []models.CompanyResp) error {
	if s.CompanyRepo == nil {
		logs.Error("CompanyRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ company ไม่ได้ถูกตั้งค่า")
	}

	var CompanyList []domains.Company

	for _, req := range reqs {
		newID := uuid.New()
		Company := domains.Company{
			CompanyID:   newID.String(),
			Company:     req.Company,
			Branch:      req.Branch,
			Address:     req.Address,
			Location:    req.Location,
			PhoneNumber: req.PhoneNumber,
			Fax:         req.Fax,
			SocialLink:  req.SocialLink,
			Status:      "activate",
		}
		CompanyList = append(CompanyList, Company)
	}

	err := s.CompanyRepo.CreateCompanysBatch(CompanyList)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Company ได้: %w", err)
	}

	return nil
}

func (s *CompanyService) GetAllCompanyservice() ([]models.CompanytReq, error) {
	domainCompanys, err := s.CompanyRepo.GetAllCompany()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล company ทั้งหมดได้")
	}

	var CompanyRequests []models.CompanytReq
	for _, domainCompany := range domainCompanys {
		if domainCompany.Status == "disable" {
			continue
		}

		CompanyRequest := models.CompanytReq{
			Company:     domainCompany.Company,
			Branch:      domainCompany.Branch,
			Address:     domainCompany.Address,
			Location:    domainCompany.Location,
			PhoneNumber: domainCompany.PhoneNumber,
			Fax:         domainCompany.Fax,
			SocialLink:  domainCompany.SocialLink,
			Status:      domainCompany.Status,
		}
		CompanyRequests = append(CompanyRequests, CompanyRequest)
	}

	return CompanyRequests, nil
}

func (s *CompanyService) GetAllCompanyAdminService() ([]models.CompanytReq, error) {
	domainCompanys, err := s.CompanyRepo.GetAllCompany()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล company ทั้งหมดได้")
	}

	var CompanyRequests []models.CompanytReq
	for _, domainCompany := range domainCompanys {
		CompanyRequest := models.CompanytReq{
			CompanyID:   domainCompany.CompanyID,
			Company:     domainCompany.Company,
			Branch:      domainCompany.Branch,
			Address:     domainCompany.Address,
			Location:    domainCompany.Location,
			PhoneNumber: domainCompany.PhoneNumber,
			Fax:         domainCompany.Fax,
			SocialLink:  domainCompany.SocialLink,
			Status:      domainCompany.Status,
		}
		CompanyRequests = append(CompanyRequests, CompanyRequest)
	}

	return CompanyRequests, nil
}

func (s *CompanyService) GetCompanyByIDService(companyID string) ([]models.CompanytReq, error) {
	domainCompanys, err := s.CompanyRepo.GetCompanyByID(companyID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล company ทั้งหมดได้")
	}

	var CompanyRequests []models.CompanytReq
	for _, domainCompany := range domainCompanys {
		CompanyRequest := models.CompanytReq{
			CompanyID:   domainCompany.CompanyID,
			Company:     domainCompany.Company,
			Branch:      domainCompany.Branch,
			Address:     domainCompany.Address,
			Location:    domainCompany.Location,
			PhoneNumber: domainCompany.PhoneNumber,
			Fax:         domainCompany.Fax,
			SocialLink:  domainCompany.SocialLink,
			Status:      domainCompany.Status,
		}
		CompanyRequests = append(CompanyRequests, CompanyRequest)
	}

	return CompanyRequests, nil
}

func (s *CompanyService) UpdateCompanyService(companyID string, updatedFields map[string]interface{}) error {
	return s.CompanyRepo.UpdateCompany(companyID, updatedFields)
}
