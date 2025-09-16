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
	"time"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/spf13/viper"
)

type WhistleBlowingsService struct {
	WhistleBlowingsRepo repositorieports.WhistleBlowingRepository
}

func NewWhistleBlowingService(WhistleBlowingsRepo repositorieports.WhistleBlowingRepository) serviceports.WhistleBlowingServices {
	if WhistleBlowingsRepo == nil {
		logs.Error("WhistleBlowingsRepo is nil")
		return nil
	}
	return &WhistleBlowingsService{
		WhistleBlowingsRepo: WhistleBlowingsRepo,
	}
}

func (s *WhistleBlowingsService) CreateWhistleBlowingService(req models.WhistleBlowingResp) error {
	if s.WhistleBlowingsRepo == nil {
		logs.Error("WhistleBlowingsRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ WhistleBlowings ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()

	domainWhistleBlowings := domains.WhistleBlowing{
		WhistleBlowingID:      newID.String(),
		DisclosureInformation: req.DisclosureInformation,
		FullName:              req.FullName,
		Email:                 req.Email,
		Topic:                 req.Topic,
		Telephone:             req.Telephone,
		ComplaintDetail:       req.ComplaintDetail,
		ComplaintFile:         req.ComplaintFile,
		Status:                "activate",
		CreatedAt:             req.CreatedAt,
	}

	err := s.WhistleBlowingsRepo.CreateWhistleBlowing(&domainWhistleBlowings)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง WhistleBlowings ได้: %w", err)
	}

	return nil
}

func (s *WhistleBlowingsService) GetAllWhistleBlowingService() ([]models.WhistleBlowingReq, error) {
	domainWhistleBlowingss, err := s.WhistleBlowingsRepo.GetAllWhistleBlowing()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล policy documents ทั้งหมดได้")
	}

	var WhistleBlowingsRequests []models.WhistleBlowingReq
	for _, domainWhistleBlowings := range domainWhistleBlowingss {
		filePath := domainWhistleBlowings.ComplaintFile
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		WhistleBlowingsRequest := models.WhistleBlowingReq{
			DisclosureInformation: domainWhistleBlowings.DisclosureInformation,
			FullName:              domainWhistleBlowings.FullName,
			ComplaintFile:         fileURL,
			Topic:                 domainWhistleBlowings.Topic,
			Telephone:             domainWhistleBlowings.Telephone,
			Email:                 domainWhistleBlowings.Email,
			ComplaintDetail:       domainWhistleBlowings.ComplaintDetail,
			Status:                domainWhistleBlowings.Status,
			CreatedAt:             domainWhistleBlowings.CreatedAt,
		}
		WhistleBlowingsRequests = append(WhistleBlowingsRequests, WhistleBlowingsRequest)
	}

	return WhistleBlowingsRequests, nil
}

func (s *WhistleBlowingsService) UploadSignedUrlWhistleBlowing(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("WhistleBlowing/%s/%s", datePath, uniqueFileName)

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
