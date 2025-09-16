package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	repositorieports "backend/internal/core/ports/repositories"
	serviceports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type InvestmentService struct {
	investmentRepo repositorieports.InvestmentRepository
}

func NewInvestmentService(investmentRepo repositorieports.InvestmentRepository) serviceports.InvestmentService {
	if investmentRepo == nil {
		logs.Error("InvestmentRepo is nil")
		return nil
	}
	return &InvestmentService{
		investmentRepo: investmentRepo,
	}
}

func (s *InvestmentService) CreateInvestmentService(req models.InvestmentResp) error {
	if s.investmentRepo == nil {
		logs.Error("InvestmentRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Investment ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	if req.Status == "" {
		req.Status = "activate"
	}

	newID := uuid.New()

	domainInvestment := domains.Investment{
		InvestmentID:   newID.String(),
		OpenPrice:      req.OpenPrice,
		HighPrice:      req.HighPrice,
		LowPrice:       req.LowPrice,
		ClosePrice:     req.ClosePrice,
		TradeVolume:    req.TradeVolume,
		TradeValue:     req.TradeValue,
		DateInvestment: req.DateInvestment,
		Status:         req.Status,
		CreatedAt:      req.CreatedAt,
	}

	err := s.investmentRepo.CreateInvestment(&domainInvestment)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Investment ได้: %w", err)
	}

	return nil
}

func (s *InvestmentService) GetAllInvestmentService() ([]models.InvestmentReq, error) {
	domainInvestments, err := s.investmentRepo.GetAllInvestment()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Investment ทั้งหมดได้")
	}

	var InvestmentRequests []models.InvestmentReq
	for _, domainInvestment := range domainInvestments {
		InvestmentRequest := models.InvestmentReq{
			OpenPrice:      domainInvestment.OpenPrice,
			HighPrice:      domainInvestment.HighPrice,
			LowPrice:       domainInvestment.LowPrice,
			ClosePrice:     domainInvestment.ClosePrice,
			TradeVolume:    domainInvestment.TradeVolume,
			TradeValue:     domainInvestment.TradeValue,
			DateInvestment: domainInvestment.DateInvestment,
			Status:         domainInvestment.Status,
			CreatedAt:      domainInvestment.CreatedAt,
		}
		InvestmentRequests = append(InvestmentRequests, InvestmentRequest)
	}

	return InvestmentRequests, nil
}

func (s *InvestmentService) GetInvestmentsByDateRange(startDate, endDate string, investment float64, shares int) ([]domains.Investment, map[string]interface{}, error) {
	investments, err := s.investmentRepo.GetInvestmentsByDateRange(startDate, endDate)
	if err != nil {
		return nil, nil, fmt.Errorf("error retrieving investments: %v", err)
	}

	buyPrice := 1.29

	var result map[string]interface{}
	for _, inv := range investments {
		sellPrice := inv.ClosePrice

		var purchaseValue, sellValue, profit, percentage float64

		// คำนวณจากจำนวนหุ้นหรือจาก Investment
		if shares > 0 {
			// หากผู้ใช้ระบุจำนวนหุ้น
			purchaseValue = float64(shares) * buyPrice
			sellValue = float64(shares) * sellPrice
		} else {
			// หากผู้ใช้ระบุ Investment
			shares = int(investment / buyPrice)
			purchaseValue = investment
			sellValue = float64(shares) * sellPrice
		}

		profit = sellValue - purchaseValue
		percentage = (profit / purchaseValue) * 100

		// จัดรูปแบบข้อมูล
		formattedBuyPrice := fmt.Sprintf("฿%.3f", buyPrice)
		formattedSellPrice := fmt.Sprintf("฿%.3f", sellPrice)
		formattedShares := fmt.Sprintf("%d", shares)
		formattedPurchaseValue := fmt.Sprintf("฿%.2f", purchaseValue)
		formattedSellValue := fmt.Sprintf("฿%.2f", sellValue)
		formattedProfit := fmt.Sprintf("฿%.2f", profit)
		formattedPercentage := fmt.Sprintf("%.2f %%", percentage)

		result = map[string]interface{}{
			"buyPrice":      formattedBuyPrice,
			"sellPrice":     formattedSellPrice,
			"shares":        formattedShares,
			"purchaseValue": formattedPurchaseValue,
			"sellValue":     formattedSellValue,
			"profit":        formattedProfit,
			"percentage":    formattedPercentage,
		}
	}

	return investments, result, nil
}
