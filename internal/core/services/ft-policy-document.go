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

type PolicyDocumentsService struct {
	policyDocumentsRepo repositorieports.PolicyDocumentRepository
}

func NewPolicyDocumentService(policyDocumentsRepo repositorieports.PolicyDocumentRepository) serviceports.PolicyDocumentServices {
	if policyDocumentsRepo == nil {
		logs.Error("PolicyDocumentsRepo is nil")
		return nil
	}
	return &PolicyDocumentsService{
		policyDocumentsRepo: policyDocumentsRepo,
	}
}

func (s *PolicyDocumentsService) CreatePolicyDocumentService(req models.PolicyDocumentResp) error {
	if s.policyDocumentsRepo == nil {
		logs.Error("policyDocumentsRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ PolicyDocuments ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainPolicyDocuments := domains.PolicyDocuments{
		PolicyDocumentID: newID.String(),
		TopicDocument:    req.TopicDocument,
		FileSize:         req.FileSize,
		FilePath:         req.FilePath,
		Topic:            req.Topic,
		Panel:            req.Panel,
		Status:           "activate",
		CreatedAt:        req.CreatedAt,
	}

	err := s.policyDocumentsRepo.CreatePolicyDocument(&domainPolicyDocuments)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง PolicyDocuments ได้: %w", err)
	}

	return nil
}

func (s *PolicyDocumentsService) GetAllPolicyDocumentService() ([]models.PolicyDocumentReq, error) {
	domainPolicyDocumentss, err := s.policyDocumentsRepo.GetAllPolicyDocument()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล policy documents ทั้งหมดได้")
	}

	var PolicyDocumentsRequests []models.PolicyDocumentReq
	for _, domainPolicyDocuments := range domainPolicyDocumentss {
		if domainPolicyDocuments.Status == "disable" {
			continue
		}
		filePath := domainPolicyDocuments.FilePath
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		PolicyDocumentsRequest := models.PolicyDocumentReq{
			TopicDocument: domainPolicyDocuments.TopicDocument,
			FileSize:      domainPolicyDocuments.FileSize,
			FilePath:      fileURL,
			Topic:         domainPolicyDocuments.Topic,
			Panel:         domainPolicyDocuments.Panel,
			Status:        domainPolicyDocuments.Status,
			CreatedAt:     domainPolicyDocuments.CreatedAt,
		}
		PolicyDocumentsRequests = append(PolicyDocumentsRequests, PolicyDocumentsRequest)
	}

	return PolicyDocumentsRequests, nil
}

func (s *PolicyDocumentsService) GetAllPolicyDocumentAdminService() ([]models.PolicyDocumentAdminReq, error) {
	domainPolicyDocumentss, err := s.policyDocumentsRepo.GetAllPolicyDocument()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล policy documents ทั้งหมดได้")
	}

	var PolicyDocumentsRequests []models.PolicyDocumentAdminReq
	for _, domainPolicyDocuments := range domainPolicyDocumentss {
		filePath := domainPolicyDocuments.FilePath
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		PolicyDocumentsRequest := models.PolicyDocumentAdminReq{
			PolicyDocumentID: domainPolicyDocuments.PolicyDocumentID,
			TopicDocument:    domainPolicyDocuments.TopicDocument,
			FileSize:         domainPolicyDocuments.FileSize,
			FilePath:         fileURL,
			Topic:            domainPolicyDocuments.Topic,
			Panel:            domainPolicyDocuments.Panel,
			Status:           domainPolicyDocuments.Status,
			CreatedAt:        domainPolicyDocuments.CreatedAt,
		}
		PolicyDocumentsRequests = append(PolicyDocumentsRequests, PolicyDocumentsRequest)
	}

	return PolicyDocumentsRequests, nil
}

func (s *PolicyDocumentsService) GetPolicyDocumentByIDService(policyDocumentID string) ([]models.PolicyDocumentAdminReq, error) {
	domainPolicyDocumentss, err := s.policyDocumentsRepo.GetPolicyDocumentsByID(policyDocumentID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล policy documents ทั้งหมดได้")
	}

	var PolicyDocumentsRequests []models.PolicyDocumentAdminReq
	for _, domainPolicyDocuments := range domainPolicyDocumentss {
		filePath := domainPolicyDocuments.FilePath
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		PolicyDocumentsRequest := models.PolicyDocumentAdminReq{
			PolicyDocumentID: domainPolicyDocuments.PolicyDocumentID,
			TopicDocument:    domainPolicyDocuments.TopicDocument,
			FileSize:         domainPolicyDocuments.FileSize,
			FilePath:         fileURL,
			Topic:            domainPolicyDocuments.Topic,
			Panel:            domainPolicyDocuments.Panel,
			Status:           domainPolicyDocuments.Status,
			CreatedAt:        domainPolicyDocuments.CreatedAt,
		}
		PolicyDocumentsRequests = append(PolicyDocumentsRequests, PolicyDocumentsRequest)
	}

	return PolicyDocumentsRequests, nil
}

func (s *PolicyDocumentsService) UpdatePolicyDocumentService(policyDocumentID string, updatedFields map[string]interface{}) error {
	return s.policyDocumentsRepo.UpdatePolicyDocument(policyDocumentID, updatedFields)
}

func (s *PolicyDocumentsService) DeleteOldImage(imageURL string) error {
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

func (s *PolicyDocumentsService) UploadSignedUrlPolicyDocument(fileName string, file io.Reader) (string, error) {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.access_key"), viper.GetString("minio.secret_key"), ""),
		Secure: useSSL,
	})
	if err != nil {
		fmt.Println("MinIO client error:", err)
		return "", fmt.Errorf("failed to create MinIO client: %w", err)
	}

	uniqueFileName := fileName

	currentDate := time.Now()
	datePath := fmt.Sprintf("%d/%02d/%02d", currentDate.Year(), currentDate.Month(), currentDate.Day())
	filePath := fmt.Sprintf("PolicyDocument/%s/%s", datePath, uniqueFileName)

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

func (s *PolicyDocumentsService) DeletePolicyDocumentService(policyDocumentID string) error {
	if policyDocumentID == "" {
		return errors.New("policyDocumentID is required")
	}
	if _, err := uuid.Parse(policyDocumentID); err != nil {
		return errors.New("invalid policyDocumentID format")
	}

	if err := s.policyDocumentsRepo.DeletePolicyDocument(policyDocumentID); err != nil {
		logs.Error("PolicyDocumentService.DeletePolicyDocument: error deleting PolicyDocument", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete PolicyDocument: %w", err)
	}

	return nil
}
