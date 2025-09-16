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

type LatestNewsService struct {
	LatestNewsRepo repositorieports.LatestNewsRepository
}

func NewLatestNewsService(LatestNewsRepo repositorieports.LatestNewsRepository) serviceports.LatestNewsService {
	if LatestNewsRepo == nil {
		return nil
	}
	return &LatestNewsService{
		LatestNewsRepo: LatestNewsRepo,
	}
}

func (s *LatestNewsService) CreateLatestNewsService(req models.LatestNewsResp) error {
	if s.LatestNewsRepo == nil {
		logs.Error("LatestNewsRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ LatestNews ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	LatestNews := domains.LatestNews{
		LatestNewsID: newID.String(),
		NewsTitle:    req.NewsTitle,
		NewsDocument: req.NewsDocument,
		FileSize:     req.FileSize,
		Status:       "activate",
	}

	err := s.LatestNewsRepo.CreateLatestNews(&LatestNews)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง LatestNews ได้: %w", err)
	}

	return nil
}

func (s *LatestNewsService) UploadSignedUrlLatestNewsImage(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("LatestNews/%s/%s", datePath, uniqueFileName)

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

func (s *LatestNewsService) GetAllLatestNewsservice() ([]models.LatestNewstReq, error) {
	domainLatestNewss, err := s.LatestNewsRepo.GetAllLatestNews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล LatestNews ทั้งหมดได้")
	}

	var LatestNewsRequests []models.LatestNewstReq

	for _, domainLatestNews := range domainLatestNewss {
		if domainLatestNews.Status == "disable" {
			continue
		}

		filePath := domainLatestNews.NewsDocument
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		thaiDate := formatThaiDate(domainLatestNews.CreatedAt)

		LatestNewsRequest := models.LatestNewstReq{
			NewsTitle:    domainLatestNews.NewsTitle,
			NewsDocument: fileURL,
			Status:       domainLatestNews.Status,
			FileSize:     domainLatestNews.FileSize,
			CreatedAt:    thaiDate,
		}

		LatestNewsRequests = append(LatestNewsRequests, LatestNewsRequest)
	}

	return LatestNewsRequests, nil
}

func formatThaiDate(t time.Time) string {
	months := []string{"ม.ค.", "ก.พ.", "มี.ค.", "เม.ย.", "พ.ค.", "มิ.ย.", "ก.ค.", "ส.ค.", "ก.ย.", "ต.ค.", "พ.ย.", "ธ.ค."}

	year := t.Year() + 543
	month := months[t.Month()-1]
	day := t.Day()

	return fmt.Sprintf("%d %s %d", day, month, year)
}

func (s *LatestNewsService) GetAllLatestNewAdminService() ([]models.LatestNewstAdminReq, error) {
	domainLatestNewss, err := s.LatestNewsRepo.GetAllLatestNews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล LatestNews ทั้งหมดได้")
	}

	var LatestNewsRequests []models.LatestNewstAdminReq

	for _, domainLatestNews := range domainLatestNewss {
		filePath := domainLatestNews.NewsDocument
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		LatestNewsRequest := models.LatestNewstAdminReq{
			LatestNewsID: domainLatestNews.LatestNewsID,
			NewsTitle:    domainLatestNews.NewsTitle,
			NewsDocument: fileURL,
			Status:       domainLatestNews.Status,
			FileSize:     domainLatestNews.FileSize,
			CreatedAt:    domainLatestNews.CreatedAt,
		}

		LatestNewsRequests = append(LatestNewsRequests, LatestNewsRequest)
	}

	return LatestNewsRequests, nil
}

func (s *LatestNewsService) GetLatestNewByIDService(latestNewsID string) ([]models.LatestNewstAdminReq, error) {
	domainLatestNewss, err := s.LatestNewsRepo.GetLatestNewByID(latestNewsID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล LatestNews ทั้งหมดได้")
	}

	var LatestNewsRequests []models.LatestNewstAdminReq

	for _, domainLatestNews := range domainLatestNewss {
		filePath := domainLatestNews.NewsDocument
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		LatestNewsRequest := models.LatestNewstAdminReq{
			LatestNewsID: domainLatestNews.LatestNewsID,
			NewsTitle:    domainLatestNews.NewsTitle,
			NewsDocument: fileURL,
			FileSize:     domainLatestNews.FileSize,
			Status:       domainLatestNews.Status,
			CreatedAt:    domainLatestNews.CreatedAt,
		}

		LatestNewsRequests = append(LatestNewsRequests, LatestNewsRequest)
	}

	return LatestNewsRequests, nil
}

func (s *LatestNewsService) UpdateLatestNewService(latestNewsID string, updatedFields map[string]interface{}) error {
	return s.LatestNewsRepo.UpdateLatestNew(latestNewsID, updatedFields)
}

func (s *LatestNewsService) DeleteOldImage(imageURL string) error {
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

func (s *LatestNewsService) DeleteLatestNewsService(LatestNewsID string) error {
	if LatestNewsID == "" {
		return errors.New("LatestNewsID is required")
	}
	if _, err := uuid.Parse(LatestNewsID); err != nil {
		return errors.New("invalid LatestNewsID format")
	}

	if err := s.LatestNewsRepo.DeleteLatestNews(LatestNewsID); err != nil {
		logs.Error("LatestNewsService.DeleteLatestNews: error deleting LatestNews", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete LatestNews: %w", err)
	}

	return nil
}
