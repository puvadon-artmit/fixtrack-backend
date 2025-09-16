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
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type DocumentService struct {
	DocumentRepo repositorieports.DocumentRepository
}

func NewDocumentService(DocumentRepo repositorieports.DocumentRepository) serviceports.DocumentService {
	if DocumentRepo == nil {
		return nil
	}
	return &DocumentService{
		DocumentRepo: DocumentRepo,
	}
}

func (s *DocumentService) CreateDocumentService(req models.DocumentResp) error {
	if s.DocumentRepo == nil {
		logs.Error("DocumentRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ Document ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	Document := domains.Document{
		DocumentID:   newID.String(),
		DocumentName: req.DocumentName,
		FileSize:     req.FileSize,
		DocumentLink: req.DocumentLink,
		TypeDocument: req.TypeDocument,
		Status:       "activate",
	}

	err := s.DocumentRepo.CreateDocument(&Document)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง Document ได้: %w", err)
	}

	return nil
}

func (s *DocumentService) GetAllDocumentservice() ([]models.DocumenttReq, error) {
	domainDocuments, err := s.DocumentRepo.GetAllDocument()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Document ทั้งหมดได้")
	}

	var DocumentRequests []models.DocumenttReq
	for _, domainDocument := range domainDocuments {
		if domainDocument.Status == "disable" {
			continue
		}
		filePath := domainDocument.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		yearCE := domainDocument.CreatedAt.Year()
		yearBE := yearCE + 543

		DocumentRequest := models.DocumenttReq{
			DocumentName: domainDocument.DocumentName,
			DocumentLink: fileURL,
			TypeDocument: domainDocument.TypeDocument,
			FileSize:     domainDocument.FileSize,
			CreatedAt:    fmt.Sprintf("%d", yearBE),
			Status:       domainDocument.Status,
		}
		DocumentRequests = append(DocumentRequests, DocumentRequest)
	}

	return DocumentRequests, nil
}

func (s *DocumentService) GetAllDocumentAdminService() ([]models.DocumentAdminReq, error) {
	domainDocuments, err := s.DocumentRepo.GetAllDocument()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Document ทั้งหมดได้")
	}

	var DocumentRequests []models.DocumentAdminReq
	for _, domainDocument := range domainDocuments {
		filePath := domainDocument.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		DocumentRequest := models.DocumentAdminReq{
			DocumentID:   domainDocument.DocumentID,
			DocumentName: domainDocument.DocumentName,
			DocumentLink: fileURL,
			TypeDocument: domainDocument.TypeDocument,
			FileSize:     domainDocument.FileSize,
			CreatedAt:    domainDocument.CreatedAt,
			Status:       domainDocument.Status,
		}
		DocumentRequests = append(DocumentRequests, DocumentRequest)
	}

	return DocumentRequests, nil
}

func (s *DocumentService) GetDocumentAdminByIDService(documentID string) ([]models.DocumentAdminReq, error) {
	domainDocuments, err := s.DocumentRepo.GetDocumentByID(documentID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Document ทั้งหมดได้")
	}

	var DocumentRequests []models.DocumentAdminReq
	for _, domainDocument := range domainDocuments {
		filePath := domainDocument.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		DocumentRequest := models.DocumentAdminReq{
			DocumentID:   domainDocument.DocumentID,
			DocumentName: domainDocument.DocumentName,
			DocumentLink: fileURL,
			TypeDocument: domainDocument.TypeDocument,
			FileSize:     domainDocument.FileSize,
			CreatedAt:    domainDocument.CreatedAt,
			Status:       domainDocument.Status,
		}
		DocumentRequests = append(DocumentRequests, DocumentRequest)
	}

	return DocumentRequests, nil
}

func (s *DocumentService) GetDocumentByTypeDocumentService(typeDocument string) ([]models.DocumenttReq, error) {
	domainDocuments, err := s.DocumentRepo.GetDocumentByTypeDocument(typeDocument)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล Document ทั้งหมดได้")
	}

	var DocumentRequests []models.DocumenttReq
	for _, domainDocument := range domainDocuments {
		if domainDocument.Status == "disable" {
			continue
		}
		filePath := domainDocument.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		fileDowloadURL, err := s.GenerateDownloadURL(filePath, domainDocument.DocumentName)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("ไม่สามารถสร้าง URL สำหรับดาวน์โหลดไฟล์ได้")
		}

		yearCE := domainDocument.CreatedAt.Year()
		yearBE := yearCE + 543

		DocumentRequest := models.DocumenttReq{
			DocumentName:     domainDocument.DocumentName,
			DocumentLink:     fileURL,
			DocumentDownload: fileDowloadURL,
			TypeDocument:     domainDocument.TypeDocument,
			FileSize:         domainDocument.FileSize,
			CreatedAt:        fmt.Sprintf("%d", yearBE),
			Status:           domainDocument.Status,
		}
		DocumentRequests = append(DocumentRequests, DocumentRequest)
	}

	return DocumentRequests, nil
}

func (s *DocumentService) GenerateDownloadURL(filePath string, onlineDocumentName string) (string, error) {
	client, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.access_key"), viper.GetString("minio.secret_key"), ""),
		Secure: true,
	})
	if err != nil {
		logs.Error("Error creating Minio client", zap.Error(err))
		return "", err
	}

	params := url.Values{}
	// ตั้งชื่อไฟล์ตาม OnlineDocumentName
	params.Set("response-content-disposition", fmt.Sprintf("attachment; filename=\"%s.pdf\"", onlineDocumentName))

	url, err := client.PresignedGetObject(context.Background(), viper.GetString("minio.bucket_name"), filePath, time.Second*3600, params)
	if err != nil {
		logs.Error("Error generating signed URL", zap.Error(err))
		return "", err
	}

	return url.String(), nil
}

func (s *DocumentService) UploadSignedUrlDocument(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("Document/%s/%s", datePath, uniqueFileName)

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

func (s *DocumentService) UpdateDocumentService(documentID string, updatedFields map[string]interface{}) error {
	return s.DocumentRepo.UpdateDocument(documentID, updatedFields)
}

func (s *DocumentService) DeleteOldImage(imageURL string) error {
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

func (s *DocumentService) DeleteDocumentService(documentID string) error {
	if documentID == "" {
		return errors.New("DocumentID is required")
	}
	if _, err := uuid.Parse(documentID); err != nil {
		return errors.New("invalid DocumentID format")
	}

	if err := s.DocumentRepo.DeleteDocument(documentID); err != nil {
		logs.Error("DocumentService.DeleteDocument: error deleting Document", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete Document: %w", err)
	}

	return nil
}
