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
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type MilestoneService struct {
	milestoneRepo repositorieports.MilestoneRepository
}

func NewMilestoneService(milestoneRepo repositorieports.MilestoneRepository) serviceports.MilestoneService {
	if milestoneRepo == nil {
		logs.Error("milestoneRepo is nil")
		return nil
	}
	return &MilestoneService{
		milestoneRepo: milestoneRepo,
	}
}

func (s *MilestoneService) CreateMilestoneService(req models.MilestoneResp) error {
	if s.milestoneRepo == nil {
		logs.Error("milestoneRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Milestone ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainMilestone := domains.Milestone{
		MilestoneID:    newID.String(),
		Month:          req.Month,
		Year:           req.Year,
		Detail:         req.Detail,
		MilestoneImage: req.MilestoneImage,
		Status:         "activate",
		CreatedAt:      req.CreatedAt,
	}

	err := s.milestoneRepo.CreateMilestone(&domainMilestone)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Milestone ได้: %w", err)
	}
	return nil
}

func (s *MilestoneService) GetAllService() ([]models.MilestoneReq, error) {
	domainMilestones, err := s.milestoneRepo.GetAllMilestone()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Milestone ทั้งหมดได้")
	}

	var milestoneRequests []models.MilestoneReq
	for _, domainMilestone := range domainMilestones {
		filePath := domainMilestone.MilestoneImage
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		milestoneRequest := models.MilestoneReq{
			Month:          domainMilestone.Month,
			Year:           domainMilestone.Year,
			Detail:         domainMilestone.Detail,
			MilestoneImage: fileURL,
			Status:         domainMilestone.Status,
			CreatedAt:      domainMilestone.CreatedAt,
		}
		milestoneRequests = append(milestoneRequests, milestoneRequest)
	}

	return milestoneRequests, nil
}

func (s *MilestoneService) GetAllAdminService() ([]models.MilestoneAdminReq, error) {
	domainMilestones, err := s.milestoneRepo.GetAllMilestone()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Milestone ทั้งหมดได้")
	}

	var milestoneRequests []models.MilestoneAdminReq
	for _, domainMilestone := range domainMilestones {

		filePath := domainMilestone.MilestoneImage
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		milestoneRequest := models.MilestoneAdminReq{
			MilestoneID:    domainMilestone.MilestoneID,
			Month:          domainMilestone.Month,
			Year:           domainMilestone.Year,
			Detail:         domainMilestone.Detail,
			MilestoneImage: fileURL,
			Status:         domainMilestone.Status,
			CreatedAt:      domainMilestone.CreatedAt,
		}
		milestoneRequests = append(milestoneRequests, milestoneRequest)
	}

	return milestoneRequests, nil
}

func (s *MilestoneService) GetMilestoneByIDService(milestoneID string) ([]models.MilestoneAdminReq, error) {
	domainMilestones, err := s.milestoneRepo.GetMilestoneByID(milestoneID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Milestone ได้")
	}

	var milestoneRequests []models.MilestoneAdminReq
	for _, domainMilestone := range domainMilestones {
		filePath := domainMilestone.MilestoneImage
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)
		milestoneRequest := models.MilestoneAdminReq{
			MilestoneID:    domainMilestone.MilestoneID,
			Month:          domainMilestone.Month,
			Year:           domainMilestone.Year,
			Detail:         domainMilestone.Detail,
			MilestoneImage: fileURL,
			Status:         domainMilestone.Status,
			CreatedAt:      domainMilestone.CreatedAt,
		}
		milestoneRequests = append(milestoneRequests, milestoneRequest)
	}

	return milestoneRequests, nil
}

func (s *MilestoneService) UpdateMilestoneervice(MilestoneID string, updatedFields map[string]interface{}) error {
	return s.milestoneRepo.UpdateMilestone(MilestoneID, updatedFields)
}

func (s *MilestoneService) DeleteMilestone(milestoneID string) error {
	if milestoneID == "" {
		return errors.New("milestoneID is required")
	}
	if _, err := uuid.Parse(milestoneID); err != nil {
		return errors.New("invalid milestoneID format")
	}

	if err := s.milestoneRepo.DeleteMilestone(milestoneID); err != nil {
		logs.Error("MilestoneService.DeleteMilestone: error deleting milestone", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete milestone: %w", err)
	}

	return nil
}

func (s *MilestoneService) DeleteOldImage(imageURL string) error {
	if imageURL == "" {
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
	objectName := strings.TrimPrefix(imageURL, fmt.Sprintf("https://%s/%s/", viper.GetString("minio.endpoint"), bucketName))

	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old image: %w", err)
	}
	return nil
}

func (s *MilestoneService) UploadSignedUrlMilestoneImage(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("Milestone/%s/%s", datePath, uniqueFileName)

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
