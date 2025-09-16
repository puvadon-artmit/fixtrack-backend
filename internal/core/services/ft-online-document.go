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
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type OnlineDocumentService struct {
	OnlineDocumentRepo repositorieports.OnlineDocumentRepository
}

func NewOnlineDocumentService(OnlineDocumentRepo repositorieports.OnlineDocumentRepository) serviceports.OnlineDocumentService {
	if OnlineDocumentRepo == nil {
		return nil
	}
	return &OnlineDocumentService{
		OnlineDocumentRepo: OnlineDocumentRepo,
	}
}

func (s *OnlineDocumentService) CreateOnlineDocumentService(req models.OnlineDocumentResp) error {
	if s.OnlineDocumentRepo == nil {
		logs.Error("OnlineDocumentRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ OnlineDocument ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	OnlineDocument := domains.OnlineDocument{
		OnlineDocumentID:       newID.String(),
		OnlineDocumentName:     req.OnlineDocumentName,
		OnlineDocumentCategory: req.OnlineDocumentCategory,
		OnlineDocumentLink:     req.OnlineDocumentLink,
		DocumentLink:           req.DocumentLink,
		FileSize:               req.FileSize,
		Status:                 "activate",
	}

	err := s.OnlineDocumentRepo.CreateOnlineDocument(&OnlineDocument)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง OnlineDocument ได้: %w", err)
	}

	return nil
}

func (s *OnlineDocumentService) GetAllOnlineDocumentservice() ([]models.OnlineDocumenttReq, error) {
	domainOnlineDocuments, err := s.OnlineDocumentRepo.GetAllOnlineDocument()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล OnlineDocument ทั้งหมดได้")
	}

	var OnlineDocumentRequests []models.OnlineDocumenttReq
	for _, domainOnlineDocument := range domainOnlineDocuments {
		if domainOnlineDocument.Status == "disable" {
			continue
		}
		filePath := domainOnlineDocument.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		yearCE := domainOnlineDocument.CreatedAt.Year()
		yearBE := yearCE + 543

		OnlineDocumentRequest := models.OnlineDocumenttReq{
			OnlineDocumentLink:     domainOnlineDocument.OnlineDocumentLink,
			OnlineDocumentName:     domainOnlineDocument.OnlineDocumentName,
			DocumentLink:           fileURL,
			OnlineDocumentCategory: domainOnlineDocument.OnlineDocumentCategory,
			FileSize:               domainOnlineDocument.FileSize,
			CreatedAt:              fmt.Sprintf("%d", yearBE),
			Status:                 domainOnlineDocument.Status,
		}
		OnlineDocumentRequests = append(OnlineDocumentRequests, OnlineDocumentRequest)
	}

	return OnlineDocumentRequests, nil
}

func (s *OnlineDocumentService) GetOnlineDocumentByOnlineDocumentCategoryService(onlineDocumentCategory string) ([]models.OnlineDocumenttReq, error) {
	domainOnlineDocuments, err := s.OnlineDocumentRepo.GetOnlineDocumentByOnlineDocumentCategory(onlineDocumentCategory)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล OnlineDocument ได้")
	}

	var OnlineDocumentRequests []models.OnlineDocumenttReq
	for _, domainOnlineDocument := range domainOnlineDocuments {

		if domainOnlineDocument.Status == "disable" {
			continue
		}
		filePath := domainOnlineDocument.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		fileDowloadURL, err := s.GenerateDownloadURL(filePath, domainOnlineDocument.OnlineDocumentName)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("ไม่สามารถสร้าง URL สำหรับดาวน์โหลดไฟล์ได้")
		}

		yearCE := domainOnlineDocument.CreatedAt.Year()
		yearBE := yearCE + 543

		OnlineDocumentRequest := models.OnlineDocumenttReq{
			OnlineDocumentName:     domainOnlineDocument.OnlineDocumentName,
			OnlineDocumentLink:     domainOnlineDocument.OnlineDocumentLink,
			DocumentLink:           fileURL,
			DocumentDownload:       fileDowloadURL,
			OnlineDocumentCategory: domainOnlineDocument.OnlineDocumentCategory,
			FileSize:               domainOnlineDocument.FileSize,
			CreatedAt:              fmt.Sprintf("%d", yearBE),
			CreatedDoc:             domainOnlineDocument.CreatedAt,
			Status:                 domainOnlineDocument.Status,
		}
		OnlineDocumentRequests = append(OnlineDocumentRequests, OnlineDocumentRequest)
	}

	sort.Slice(OnlineDocumentRequests, func(i, j int) bool {
		return OnlineDocumentRequests[i].CreatedDoc.After(OnlineDocumentRequests[j].CreatedDoc)
	})

	return OnlineDocumentRequests, nil
}

func (s *OnlineDocumentService) GenerateDownloadURL(filePath string, onlineDocumentName string) (string, error) {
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
func (s *OnlineDocumentService) GetOnlineDocumentByOnlineDocumentNameService(onlineDocumentName string) ([]models.OnlineDocumentTimeReq, error) {
	domainOnlineDocuments, err := s.OnlineDocumentRepo.GetOnlineDocumentByOnlineDocumentName(onlineDocumentName)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล OnlineDocument ได้")
	}

	minioEndpoint := viper.GetString("minio.endpoint")
	bucketName := viper.GetString("minio.bucket_name")

	var onlineDocumentRequests []models.OnlineDocumentTimeReq
	for _, doc := range domainOnlineDocuments {

		onlineDocumentRequests = append(onlineDocumentRequests, models.OnlineDocumentTimeReq{
			OnlineDocumentName:     doc.OnlineDocumentName,
			OnlineDocumentLink:     fmt.Sprintf("https://%s/%s/%s", minioEndpoint, bucketName, doc.OnlineDocumentLink),
			DocumentLink:           fmt.Sprintf("https://%s/%s/%s", minioEndpoint, bucketName, doc.DocumentLink),
			OnlineDocumentCategory: doc.OnlineDocumentCategory,
			FileSize:               doc.FileSize,
			CreatedAt:              doc.CreatedAt,
			Status:                 doc.Status,
		})
	}

	return onlineDocumentRequests, nil
}

func (s *OnlineDocumentService) GetOnlineDocumenAdmin() ([]models.OnlineDocumentTimeReq, error) {
	domainOnlineDocuments, err := s.OnlineDocumentRepo.GetAllOnlineDocument()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล OnlineDocument ได้")
	}

	minioEndpoint := viper.GetString("minio.endpoint")
	bucketName := viper.GetString("minio.bucket_name")

	var onlineDocumentRequests []models.OnlineDocumentTimeReq
	for _, doc := range domainOnlineDocuments {

		onlineDocumentRequests = append(onlineDocumentRequests, models.OnlineDocumentTimeReq{
			OnlineDocumentID:       doc.OnlineDocumentID,
			OnlineDocumentName:     doc.OnlineDocumentName,
			OnlineDocumentLink:     fmt.Sprintf("https://%s/%s/%s", minioEndpoint, bucketName, doc.OnlineDocumentLink),
			DocumentLink:           fmt.Sprintf("https://%s/%s/%s", minioEndpoint, bucketName, doc.DocumentLink),
			OnlineDocumentCategory: doc.OnlineDocumentCategory,
			FileSize:               doc.FileSize,
			CreatedAt:              doc.CreatedAt,
			Status:                 doc.Status,
		})
	}

	return onlineDocumentRequests, nil
}

func (s *OnlineDocumentService) GetOnlineDocumentByIDService(onlineDocumentID string) ([]models.OnlineDocumentTimeReq, error) {
	domainOnlineDocuments, err := s.OnlineDocumentRepo.GetOnlineDocumentByID(onlineDocumentID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล OnlineDocument ได้")
	}

	minioEndpoint := viper.GetString("minio.endpoint")
	bucketName := viper.GetString("minio.bucket_name")

	var onlineDocumentRequests []models.OnlineDocumentTimeReq
	for _, doc := range domainOnlineDocuments {

		onlineDocumentRequests = append(onlineDocumentRequests, models.OnlineDocumentTimeReq{
			OnlineDocumentID:       doc.OnlineDocumentID,
			OnlineDocumentName:     doc.OnlineDocumentName,
			OnlineDocumentLink:     fmt.Sprintf("https://%s/%s/%s", minioEndpoint, bucketName, doc.OnlineDocumentLink),
			DocumentLink:           fmt.Sprintf("https://%s/%s/%s", minioEndpoint, bucketName, doc.DocumentLink),
			OnlineDocumentCategory: doc.OnlineDocumentCategory,
			FileSize:               doc.FileSize,
			CreatedAt:              doc.CreatedAt,
			Status:                 doc.Status,
		})
	}

	return onlineDocumentRequests, nil
}

func (s *OnlineDocumentService) DeleteOnlineDocumentService(onlineDocumentID string) error {
	if onlineDocumentID == "" {
		return errors.New("onlineDocumentID is required")
	}
	if _, err := uuid.Parse(onlineDocumentID); err != nil {
		return errors.New("invalid OnlineDocumentID format")
	}

	if err := s.OnlineDocumentRepo.DeleteOnlineDocument(onlineDocumentID); err != nil {
		logs.Error("OnlineDocumentService.DeleteOnlineDocument: error deleting OnlineDocument", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete OnlineDocument: %w", err)
	}

	return nil
}

func (s *OnlineDocumentService) DeleteFile(fileURL string) error {
	if fileURL == "" {
		return fmt.Errorf("fileURL is empty, cannot delete image from MinIO")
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

	// แยกชื่อไฟล์โดยตรงจาก URL
	objectName := strings.TrimPrefix(fileURL, fmt.Sprintf("https://%s/%s/", viper.GetString("minio.endpoint"), bucketName))
	if objectName == "" {
		return fmt.Errorf("objectName is empty after trimming prefix")
	}

	// ตรวจสอบค่า objectName
	log.Println("Object name to delete:", objectName)

	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old image: %w", err)
	}
	return nil
}

func (s *OnlineDocumentService) UpdateOnlineDocumentService(onlineDocumentID string, updatedFields map[string]interface{}) error {
	return s.OnlineDocumentRepo.UpdateOnlineDocument(onlineDocumentID, updatedFields)
}

func (s *OnlineDocumentService) UploadSignedUrlOnlineDocument(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("OnlineDocument/%s/%s", datePath, uniqueFileName)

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
