package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	repositorieports "backend/internal/core/ports/repositories"
	serviceports "backend/internal/core/ports/services"
	"backend/internal/pkgs/logs"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type ExecutiveBoardService struct {
	ExecutiveBoardRepo repositorieports.ExecutiveBoardRepository
	minioClient        *minio.Client
}

func NewExecutiveBoardService(ExecutiveBoardRepo repositorieports.ExecutiveBoardRepository) serviceports.ExecutiveBoardService {
	if ExecutiveBoardRepo == nil {
		return nil
	}
	minioClient, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.access_key"), viper.GetString("minio.secret_key"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	return &ExecutiveBoardService{
		ExecutiveBoardRepo: ExecutiveBoardRepo,
		minioClient:        minioClient,
	}
}

func (s *ExecutiveBoardService) CreateExecutiveBoardService(req models.ExecutiveBoardResp) error {
	newID := uuid.New()

	ExecutiveBoard := domains.ExecutiveBoard{
		ExecutiveBoardID:       newID.String(),
		NameExecutive:          req.NameExecutive,
		Position:               req.Position,
		ImageExecutive:         req.ImageExecutive,
		AppointmentDate:        req.AppointmentDate,
		Age:                    req.Age,
		EducationQualification: req.EducationQualification,
		TrainingHistory:        req.TrainingHistory,
		ShareholdingPercentage: req.ShareholdingPercentage,
		FamilyRelations:        req.FamilyRelations,
		WorkExperience:         req.WorkExperience,
		OtherOrganizations:     req.OtherOrganizations,
		Status:                 "activate",
	}

	err := s.ExecutiveBoardRepo.CreateExecutiveBoardsBatch(&ExecutiveBoard)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create executive board: %w", err)
	}

	return nil
}

func (s *ExecutiveBoardService) GetAllExecutiveBoardervice() ([]models.ExecutiveBoardtReq, error) {
	domainExecutiveBoards, err := s.ExecutiveBoardRepo.GetAllExecutiveBoard()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล policy ExecutiveBoards ทั้งหมดได้")
	}

	var ExecutiveBoardRequests []models.ExecutiveBoardtReq
	for _, domainExecutiveBoard := range domainExecutiveBoards {
		if domainExecutiveBoard.Status == "disable" {
			continue
		}

		filePath := domainExecutiveBoard.ImageExecutive

		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		ExecutiveBoardRequest := models.ExecutiveBoardtReq{
			NameExecutive:          domainExecutiveBoard.NameExecutive,
			Position:               domainExecutiveBoard.Position,
			ImageExecutive:         fileURL,
			AppointmentDate:        domainExecutiveBoard.AppointmentDate,
			Age:                    domainExecutiveBoard.Age,
			EducationQualification: domainExecutiveBoard.EducationQualification,
			TrainingHistory:        domainExecutiveBoard.TrainingHistory,
			ShareholdingPercentage: domainExecutiveBoard.ShareholdingPercentage,
			FamilyRelations:        domainExecutiveBoard.FamilyRelations,
			WorkExperience:         domainExecutiveBoard.WorkExperience,
			OtherOrganizations:     domainExecutiveBoard.OtherOrganizations,
			Status:                 domainExecutiveBoard.Status,
		}
		ExecutiveBoardRequests = append(ExecutiveBoardRequests, ExecutiveBoardRequest)
	}

	return ExecutiveBoardRequests, nil
}

func (s *ExecutiveBoardService) GetAllExecutiveBoardAdminService() ([]models.ExecutiveBoardtReq, error) {
	domainExecutiveBoards, err := s.ExecutiveBoardRepo.GetAllExecutiveBoard()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล policy ExecutiveBoards ทั้งหมดได้")
	}

	var ExecutiveBoardRequests []models.ExecutiveBoardtReq
	for _, domainExecutiveBoard := range domainExecutiveBoards {
		if domainExecutiveBoard.Status == "disable" {
			continue
		}

		filePath := domainExecutiveBoard.ImageExecutive

		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		ExecutiveBoardRequest := models.ExecutiveBoardtReq{
			ExecutiveBoardID:       domainExecutiveBoard.ExecutiveBoardID,
			NameExecutive:          domainExecutiveBoard.NameExecutive,
			Position:               domainExecutiveBoard.Position,
			ImageExecutive:         fileURL,
			AppointmentDate:        domainExecutiveBoard.AppointmentDate,
			Age:                    domainExecutiveBoard.Age,
			EducationQualification: domainExecutiveBoard.EducationQualification,
			TrainingHistory:        domainExecutiveBoard.TrainingHistory,
			ShareholdingPercentage: domainExecutiveBoard.ShareholdingPercentage,
			FamilyRelations:        domainExecutiveBoard.FamilyRelations,
			WorkExperience:         domainExecutiveBoard.WorkExperience,
			OtherOrganizations:     domainExecutiveBoard.OtherOrganizations,
			Status:                 domainExecutiveBoard.Status,
		}
		ExecutiveBoardRequests = append(ExecutiveBoardRequests, ExecutiveBoardRequest)
	}

	return ExecutiveBoardRequests, nil
}

func (s *ExecutiveBoardService) UploadSignedUrlExecutiveBoardImage(fileName string, file io.Reader) (string, error) {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.access_key"), viper.GetString("minio.secret_key"), ""),
		Secure: useSSL,
	})
	if err != nil {
		fmt.Println("MinIO client error:", err)
		return "", fmt.Errorf("failed to create MinIO client: %w", err)
	}

	uniqueFileName := fmt.Sprintf("%s_%s", uuid.New().String()[:4], fileName)

	currentDate := time.Now()
	datePath := fmt.Sprintf("%d/%02d/%02d", currentDate.Year(), currentDate.Month(), currentDate.Day())
	filePath := fmt.Sprintf("ExecutiveBoard/%s/%s", datePath, uniqueFileName)

	expires := time.Minute * 10
	presignedURL, err := minioClient.PresignedPutObject(context.Background(), viper.GetString("minio.bucket_name"), filePath, expires)
	if err != nil {
		fmt.Println("Presigned URL error:", err)
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	buf := new(bytes.Buffer)
	header := make([]byte, 512)
	n, err := io.ReadFull(file, header)
	if err != nil && err != io.ErrUnexpectedEOF {
		fmt.Println("Failed to read file header:", err)
		return "", fmt.Errorf("failed to read file header: %w", err)
	}

	contentType := http.DetectContentType(header[:n])
	fmt.Println("Detected Content-Type:", contentType)

	_, err = buf.Write(header[:n])
	if err != nil {
		return "", fmt.Errorf("failed to write header data to buffer: %w", err)
	}
	_, err = io.Copy(buf, file)
	if err != nil {
		fmt.Println("Failed to copy file data to buffer:", err)
		return "", fmt.Errorf("failed to copy file data to buffer: %w", err)
	}

	req, err := http.NewRequest("PUT", presignedURL.String(), buf)
	if err != nil {
		fmt.Println("HTTP request creation error:", err)
		return "", fmt.Errorf("failed to create HTTP request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)

	client := &http.Client{}
	res, err := client.Do(req)
	if err != nil {
		fmt.Println("File upload error:", err)
		return "", fmt.Errorf("failed to upload file: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		fmt.Println("File upload failed, status:", res.Status, "body:", string(body))
		return "", fmt.Errorf("failed to upload file, status: %s", res.Status)
	}
	fmt.Println("File uploaded successfully, status:", res.Status)

	return filePath, nil
}

func (s *ExecutiveBoardService) GetExecutiveBoardByNameService(name string) ([]models.ExecutiveBoardtReq, error) {
	domainExecutiveBoards, err := s.ExecutiveBoardRepo.GetExecutiveBoardByName(name)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล executive board ได้ตามชื่อที่ระบุ")
	}

	var ExecutiveBoardRequests []models.ExecutiveBoardtReq
	for _, domainExecutiveBoard := range domainExecutiveBoards {
		filePath := domainExecutiveBoard.ImageExecutive
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		ExecutiveBoardRequest := models.ExecutiveBoardtReq{
			NameExecutive:          domainExecutiveBoard.NameExecutive,
			Position:               domainExecutiveBoard.Position,
			ImageExecutive:         fileURL,
			AppointmentDate:        domainExecutiveBoard.AppointmentDate,
			Age:                    domainExecutiveBoard.Age,
			EducationQualification: domainExecutiveBoard.EducationQualification,
			TrainingHistory:        domainExecutiveBoard.TrainingHistory,
			ShareholdingPercentage: domainExecutiveBoard.ShareholdingPercentage,
			FamilyRelations:        domainExecutiveBoard.FamilyRelations,
			WorkExperience:         domainExecutiveBoard.WorkExperience,
			OtherOrganizations:     domainExecutiveBoard.OtherOrganizations,
			Status:                 domainExecutiveBoard.Status,
		}
		ExecutiveBoardRequests = append(ExecutiveBoardRequests, ExecutiveBoardRequest)
	}
	return ExecutiveBoardRequests, nil
}

func (s *ExecutiveBoardService) GetExecutiveBoardByIDService(executiveBoardID string) ([]models.ExecutiveBoardtReq, error) {
	domainExecutiveBoards, err := s.ExecutiveBoardRepo.GetExecutiveBoardByID(executiveBoardID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล executive board ได้ตามชื่อที่ระบุ")
	}

	var ExecutiveBoardRequests []models.ExecutiveBoardtReq
	for _, domainExecutiveBoard := range domainExecutiveBoards {
		filePath := domainExecutiveBoard.ImageExecutive
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		ExecutiveBoardRequest := models.ExecutiveBoardtReq{
			ExecutiveBoardID:       domainExecutiveBoard.ExecutiveBoardID,
			NameExecutive:          domainExecutiveBoard.NameExecutive,
			Position:               domainExecutiveBoard.Position,
			ImageExecutive:         fileURL,
			AppointmentDate:        domainExecutiveBoard.AppointmentDate,
			Age:                    domainExecutiveBoard.Age,
			EducationQualification: domainExecutiveBoard.EducationQualification,
			TrainingHistory:        domainExecutiveBoard.TrainingHistory,
			ShareholdingPercentage: domainExecutiveBoard.ShareholdingPercentage,
			FamilyRelations:        domainExecutiveBoard.FamilyRelations,
			WorkExperience:         domainExecutiveBoard.WorkExperience,
			OtherOrganizations:     domainExecutiveBoard.OtherOrganizations,
			Status:                 domainExecutiveBoard.Status,
		}
		ExecutiveBoardRequests = append(ExecutiveBoardRequests, ExecutiveBoardRequest)
	}
	return ExecutiveBoardRequests, nil
}

func (s *ExecutiveBoardService) UpdateExecutiveBoardService(executiveBoardID string, updatedFields map[string]interface{}) error {
	return s.ExecutiveBoardRepo.UpdateExecutiveBoard(executiveBoardID, updatedFields)
}

func (s *ExecutiveBoardService) DeleteExecutiveBoardService(executiveBoardID string) error {
	if executiveBoardID == "" {
		return errors.New("ExecutiveBoardID is required")
	}
	if _, err := uuid.Parse(executiveBoardID); err != nil {
		return errors.New("invalid ExecutiveBoardID format")
	}

	if err := s.ExecutiveBoardRepo.DeleteExecutiveBoard(executiveBoardID); err != nil {
		logs.Error("ExecutiveBoardService.DeleteExecutiveBoard: error deleting ExecutiveBoard", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete ExecutiveBoard: %w", err)
	}

	return nil
}

func (s *ExecutiveBoardService) DeleteOldFile(File string) error {
	if File == "" {
		return fmt.Errorf("imageURL is empty, cannot delete image from MinIO")
	}
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.access_key"), viper.GetString("minio.secret_key"), ""),
		Secure: useSSL,
	})
	if err != nil {
		return fmt.Errorf("failed to create MinIO client: %w", err)
	}

	bucketName := viper.GetString("minio.bucket_name")
	objectName := strings.TrimPrefix(File, fmt.Sprintf("https://%s/%s/", viper.GetString("minio.endpoint"), bucketName))

	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old image: %w", err)
	}
	return nil
}
