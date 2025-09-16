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
	"go.uber.org/zap"
)

type CalendarService struct {
	CalendarRepo repositorieports.CalendarRepository
}

func NewCalendarService(CalendarRepo repositorieports.CalendarRepository) serviceports.CalendarService {
	if CalendarRepo == nil {
		return nil
	}
	return &CalendarService{
		CalendarRepo: CalendarRepo,
	}
}

func (s *CalendarService) CreateCalendarService(req models.CalendarResp) error {
	if s.CalendarRepo == nil {
		logs.Error("CalendarRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Calendar ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	Calendar := domains.Calendar{
		CalendarID: newID.String(),
		PlanName:   req.PlanName,
		PlanDetail: req.PlanDetail,
		Date:       req.Date,
		Status:     "activate",
	}

	err := s.CalendarRepo.CreateCalendar(&Calendar)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Calendar ได้: %w", err)
	}

	return nil
}

func (s *CalendarService) GetAllCalendarservice() ([]models.CalendarReq, error) {
	domainCalendars, err := s.CalendarRepo.GetAllCalendar()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Calendar ทั้งหมดได้")
	}

	var CalendarRequests []models.CalendarReq
	for _, domainCalendar := range domainCalendars {
		yearCE := domainCalendar.CreatedAt.Year()
		yearBE := yearCE + 543

		CalendarRequest := models.CalendarReq{
			PlanName:   domainCalendar.PlanName,
			PlanDetail: domainCalendar.PlanDetail,
			Date:       domainCalendar.Date,
			Status:     domainCalendar.Status,
			CreatedAt:  fmt.Sprintf("%d", yearBE),
		}
		CalendarRequests = append(CalendarRequests, CalendarRequest)
	}

	return CalendarRequests, nil
}

func (s *CalendarService) GetAllCalendarAdminservice() ([]models.CalendarAdminReq, error) {
	domainCalendars, err := s.CalendarRepo.GetAllCalendar()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Calendar ทั้งหมดได้")
	}

	var CalendarRequests []models.CalendarAdminReq
	for _, domainCalendar := range domainCalendars {

		CalendarRequest := models.CalendarAdminReq{
			CalendarID: domainCalendar.CalendarID,
			PlanName:   domainCalendar.PlanName,
			PlanDetail: domainCalendar.PlanDetail,
			Date:       domainCalendar.Date,
			Status:     domainCalendar.Status,
			CreatedAt:  domainCalendar.CreatedAt,
			UpdatedAt:  domainCalendar.UpdatedAt,
		}
		CalendarRequests = append(CalendarRequests, CalendarRequest)
	}

	return CalendarRequests, nil
}

func (s *CalendarService) GetCalendarByDateService(date string) ([]models.CalendarReq, error) {
	domainCalendars, err := s.CalendarRepo.GetCalendarByDate(date)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Calendar ทั้งหมดได้")
	}

	var CalendarRequests []models.CalendarReq
	for _, domainCalendar := range domainCalendars {

		yearCE := domainCalendar.CreatedAt.Year()
		yearBE := yearCE + 543

		CalendarRequest := models.CalendarReq{
			PlanName:   domainCalendar.PlanName,
			PlanDetail: domainCalendar.PlanDetail,
			CreatedAt:  fmt.Sprintf("%d", yearBE),
			Status:     domainCalendar.Status,
		}
		CalendarRequests = append(CalendarRequests, CalendarRequest)
	}

	return CalendarRequests, nil
}

func (s *CalendarService) GetCalendarByIDService(CalendarID string) ([]models.CalendarAdminReq, error) {
	domainCalendars, err := s.CalendarRepo.GetCalendarByID(CalendarID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Calendar ได้")
	}

	var CalendarRequests []models.CalendarAdminReq
	for _, domainCalendar := range domainCalendars {
		CalendarRequest := models.CalendarAdminReq{
			CalendarID: domainCalendar.CalendarID,
			PlanName:   domainCalendar.PlanName,
			PlanDetail: domainCalendar.PlanDetail,
			Date:       domainCalendar.Date,
			Status:     domainCalendar.Status,
		}
		CalendarRequests = append(CalendarRequests, CalendarRequest)
	}

	return CalendarRequests, nil
}

func (s *CalendarService) UpdateCalendarService(CalendarID string, updatedFields map[string]interface{}) error {
	return s.CalendarRepo.UpdateCalendar(CalendarID, updatedFields)
}

func (s *CalendarService) DeleteCalendarService(calendarID string) error {
	if calendarID == "" {
		return errors.New("CalendarID is required")
	}
	if _, err := uuid.Parse(calendarID); err != nil {
		return errors.New("invalid CalendarID format")
	}

	if err := s.CalendarRepo.DeleteCalendar(calendarID); err != nil {
		logs.Error("CalendarService.DeleteCalendar: error deleting Calendar", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete Calendar: %w", err)
	}

	return nil
}
