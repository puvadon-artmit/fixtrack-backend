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

type InvestorDocService struct {
	InvestorDocRepo repositorieports.InvestorDocRepository
}

func NewInvestorDocService(InvestorDocRepo repositorieports.InvestorDocRepository) serviceports.InvestorDocService {
	if InvestorDocRepo == nil {
		logs.Error("InvestorDocRepo is nil")
		return nil
	}
	return &InvestorDocService{
		InvestorDocRepo: InvestorDocRepo,
	}
}

func (s *InvestorDocService) CreateInvestorDocService(req models.InvestorDocResp) error {
	if s.InvestorDocRepo == nil {
		logs.Error("InvestorDocRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ InvestorDoc ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	if req.Status == "" {
		req.Status = "activate"
	}

	newID := uuid.New()

	domainInvestorDoc := domains.InvestorDoc{
		InvestorDocID:   newID.String(),
		InvestorDocName: req.InvestorDocName,
		DocumentLink:    req.DocumentLink,
		TypeDocument:    req.TypeDocument,
		Year:            req.Year,
		FileSize:        req.FileSize,
		Status:          req.Status,
		CreatedAt:       req.CreatedAt,
	}

	err := s.InvestorDocRepo.CreateInvestorDoc(&domainInvestorDoc)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง InvestorDoc ได้: %w", err)
	}

	return nil
}

func (s *InvestorDocService) GetAllInvestorDocService() ([]models.InvestorDocReq, error) {
	domainInvestorDocs, err := s.InvestorDocRepo.GetAllInvestorDoc()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล InvestorDoc ทั้งหมดได้")
	}

	var InvestorDocRequests []models.InvestorDocReq
	for _, domainInvestorDoc := range domainInvestorDocs {
		if domainInvestorDoc.Status == "disable" {
			continue
		}
		InvestorDocRequest := models.InvestorDocReq{
			InvestorDocID:   domainInvestorDoc.InvestorDocID,
			InvestorDocName: domainInvestorDoc.InvestorDocName,
			DocumentLink:    domainInvestorDoc.DocumentLink,
			TypeDocument:    domainInvestorDoc.TypeDocument,
			Year:            domainInvestorDoc.Year,
			FileSize:        domainInvestorDoc.FileSize,
			Status:          domainInvestorDoc.Status,
			CreatedAt:       domainInvestorDoc.CreatedAt,
		}
		InvestorDocRequests = append(InvestorDocRequests, InvestorDocRequest)
	}

	return InvestorDocRequests, nil
}

func (s *InvestorDocService) GetInvestorDocsFilterService(name, docType string, years []int64) ([]models.InvestorDocReq, error) {
	domainInvestorDocs, err := s.InvestorDocRepo.GetInvestorDocsFilter(name, docType, years)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล InvestorDoc ตามเงื่อนไขได้")
	}

	var InvestorDocRequests []models.InvestorDocReq
	for _, domainInvestorDoc := range domainInvestorDocs {
		if domainInvestorDoc.Status == "disable" {
			continue
		}
		filePath := domainInvestorDoc.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		InvestorDocRequest := models.InvestorDocReq{
			InvestorDocName: domainInvestorDoc.InvestorDocName,
			DocumentLink:    fileURL,
			TypeDocument:    domainInvestorDoc.TypeDocument,
			Year:            domainInvestorDoc.Year,
			FileSize:        domainInvestorDoc.FileSize,
			Status:          domainInvestorDoc.Status,
			CreatedAt:       domainInvestorDoc.CreatedAt,
		}
		InvestorDocRequests = append(InvestorDocRequests, InvestorDocRequest)
	}

	return InvestorDocRequests, nil
}

func (s *InvestorDocService) GetAllInvestorDocAdminService() ([]models.InvestorDocReq, error) {
	domainInvestorDocs, err := s.InvestorDocRepo.GetAllInvestorDoc()
	if err != nil {
		logs.Error("Failed to retrieve investor documents", zap.Error(err))
		return nil, errors.New("unable to retrieve investor document data")
	}

	var investorDocResponses []models.InvestorDocReq
	for _, domainInvestorDoc := range domainInvestorDocs {
		investorDocResponse := models.InvestorDocReq{
			InvestorDocID:   domainInvestorDoc.InvestorDocID,
			InvestorDocName: domainInvestorDoc.InvestorDocName,
			DocumentLink:    domainInvestorDoc.DocumentLink,
			TypeDocument:    domainInvestorDoc.TypeDocument,
			Year:            domainInvestorDoc.Year,
			FileSize:        domainInvestorDoc.FileSize,
			Status:          domainInvestorDoc.Status,
			CreatedAt:       domainInvestorDoc.CreatedAt,
		}
		investorDocResponses = append(investorDocResponses, investorDocResponse)
	}

	return investorDocResponses, nil
}

func (s *InvestorDocService) GetInvestorDocByIDService(investorDocID string) ([]models.InvestorDocReq, error) {
	domainInvestorDocs, err := s.InvestorDocRepo.GetInvestorDocByID(investorDocID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล InvestorDoc ทั้งหมดได้")
	}

	var InvestorDocRequests []models.InvestorDocReq
	for _, domainInvestorDoc := range domainInvestorDocs {
		InvestorDocRequest := models.InvestorDocReq{
			InvestorDocID:   domainInvestorDoc.InvestorDocID,
			InvestorDocName: domainInvestorDoc.InvestorDocName,
			DocumentLink:    domainInvestorDoc.DocumentLink,
			TypeDocument:    domainInvestorDoc.TypeDocument,
			Year:            domainInvestorDoc.Year,
			FileSize:        domainInvestorDoc.FileSize,
			Status:          domainInvestorDoc.Status,
			CreatedAt:       domainInvestorDoc.CreatedAt,
		}
		InvestorDocRequests = append(InvestorDocRequests, InvestorDocRequest)
	}

	return InvestorDocRequests, nil
}

func (s *InvestorDocService) UpdateInvestorDocService(investorDocID string, updatedFields map[string]interface{}) error {
	return s.InvestorDocRepo.UpdateInvestorDoc(investorDocID, updatedFields)
}

func (s *InvestorDocService) UploadSignedUrlInvestorDoc(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("InvestorDoc/%s/%s", datePath, uniqueFileName)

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

func (s *InvestorDocService) DeleteOldFile(fileURL string) error {
	if fileURL == "" {
		return fmt.Errorf("fileURL is empty, cannot delete file from MinIO")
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
	objectName := strings.TrimPrefix(fileURL, fmt.Sprintf("https://%s/%s/", viper.GetString("minio.endpoint"), bucketName))

	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old file: %w", err)
	}
	return nil
}

func (s *InvestorDocService) DeleteInvestorDocService(InvestorDocID string) error {
	if InvestorDocID == "" {
		return errors.New("InvestorDocID is required")
	}
	if _, err := uuid.Parse(InvestorDocID); err != nil {
		return errors.New("invalid InvestorDocID format")
	}

	if err := s.InvestorDocRepo.DeleteInvestorDoc(InvestorDocID); err != nil {
		logs.Error("InvestorDocService.DeleteInvestorDoc: error deleting InvestorDoc", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete InvestorDoc: %w", err)
	}

	return nil
}
