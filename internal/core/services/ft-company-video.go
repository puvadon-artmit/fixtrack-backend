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

type CompanyVideoService struct {
	CompanyVideoRepo repositorieports.CompanyVideoRepository
}

func NewCompanyVideoService(CompanyVideoRepo repositorieports.CompanyVideoRepository) serviceports.CompanyVideoService {
	if CompanyVideoRepo == nil {
		return nil
	}
	return &CompanyVideoService{
		CompanyVideoRepo: CompanyVideoRepo,
	}
}

func (s *CompanyVideoService) CreateCompanyVideoService(req models.CompanyVideoResp) error {
	if s.CompanyVideoRepo == nil {
		logs.Error("CompanyVideoRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ CompanyVideo ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	CompanyVideo := domains.CompanyVideo{
		CompanyVideoID:   newID.String(),
		CompanyVideoName: req.CompanyVideoName,
		CoverVideo:       req.CoverVideo,
		CompanyVideoType: req.CompanyVideoType,
		VideoLink:        req.VideoLink,
		Status:           "activate",
	}

	err := s.CompanyVideoRepo.CreateCompanyVideo(&CompanyVideo)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง CompanyVideo ได้: %w", err)
	}

	return nil
}

func (s *CompanyVideoService) GetAllCompanyVideoservice() ([]models.CompanyVideoReq, error) {
	domainCompanyVideos, err := s.CompanyVideoRepo.GetAllCompanyVideo()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล CompanyVideo ทั้งหมดได้")
	}

	var CompanyVideoRequests []models.CompanyVideoReq
	for _, domainCompanyVideo := range domainCompanyVideos {
		if domainCompanyVideo.Status == "disable" {
			continue
		}
		videoPath := domainCompanyVideo.VideoLink
		coverPath := domainCompanyVideo.CoverVideo

		var videoFileURL, coverFileURL string

		if videoPath != "" {
			videoFileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), videoPath)
		}
		if coverPath != "" {
			coverFileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), coverPath)
		}
		yearCE := domainCompanyVideo.CreatedAt.Year()
		yearBE := yearCE + 543

		CompanyVideoRequest := models.CompanyVideoReq{
			CompanyVideoName: domainCompanyVideo.CompanyVideoName,
			CoverVideo:       coverFileURL,
			CompanyVideoType: domainCompanyVideo.CompanyVideoType,
			VideoLink:        videoFileURL,
			Status:           domainCompanyVideo.Status,
			CreatedAt:        fmt.Sprintf("%d", yearBE),
		}
		CompanyVideoRequests = append(CompanyVideoRequests, CompanyVideoRequest)
	}

	return CompanyVideoRequests, nil
}

func (s *CompanyVideoService) GetAllCompanyVideoAdminservice() ([]models.CompanyVideoAdminReq, error) {
	domainCompanyVideos, err := s.CompanyVideoRepo.GetAllCompanyVideo()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล CompanyVideo ทั้งหมดได้")
	}

	var CompanyVideoRequests []models.CompanyVideoAdminReq
	for _, domainCompanyVideo := range domainCompanyVideos {
		videoPath := domainCompanyVideo.VideoLink
		coverPath := domainCompanyVideo.CoverVideo

		var videoFileURL, coverFileURL string

		if videoPath != "" {
			videoFileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), videoPath)
		}
		if coverPath != "" {
			coverFileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), coverPath)
		}

		CompanyVideoRequest := models.CompanyVideoAdminReq{
			CompanyVideoID:   domainCompanyVideo.CompanyVideoID,
			CompanyVideoName: domainCompanyVideo.CompanyVideoName,
			CoverVideo:       coverFileURL,
			CompanyVideoType: domainCompanyVideo.CompanyVideoType,
			VideoLink:        videoFileURL,
			Status:           domainCompanyVideo.Status,
			CreatedAt:        domainCompanyVideo.CreatedAt,
		}
		CompanyVideoRequests = append(CompanyVideoRequests, CompanyVideoRequest)
	}

	return CompanyVideoRequests, nil
}

func (s *CompanyVideoService) GetCompanyVideoByIDService(companyVideoID string) ([]models.CompanyVideoAdminReq, error) {
	domainCompanyVideos, err := s.CompanyVideoRepo.GetCompanyVideoByID(companyVideoID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล CompanyVideo ทั้งหมดได้")
	}

	var CompanyVideoRequests []models.CompanyVideoAdminReq
	for _, domainCompanyVideo := range domainCompanyVideos {
		videoPath := domainCompanyVideo.VideoLink
		coverPath := domainCompanyVideo.CoverVideo

		var videoFileURL, coverFileURL string

		if videoPath != "" {
			videoFileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), videoPath)
		}
		if coverPath != "" {
			coverFileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), coverPath)
		}

		CompanyVideoRequest := models.CompanyVideoAdminReq{
			CompanyVideoID:   domainCompanyVideo.CompanyVideoID,
			CompanyVideoName: domainCompanyVideo.CompanyVideoName,
			CoverVideo:       coverFileURL,
			CompanyVideoType: domainCompanyVideo.CompanyVideoType,
			VideoLink:        videoFileURL,
			Status:           domainCompanyVideo.Status,
			CreatedAt:        domainCompanyVideo.CreatedAt,
		}
		CompanyVideoRequests = append(CompanyVideoRequests, CompanyVideoRequest)
	}

	return CompanyVideoRequests, nil
}

func (s *CompanyVideoService) GetCompanyVideoByCompanyVideoTypeService(companyVideoType string) ([]models.CompanyVideoReq, error) {
	domainCompanyVideos, err := s.CompanyVideoRepo.GetCompanyVideoByCompanyVideoType(companyVideoType)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล CompanyVideo ทั้งหมดได้")
	}

	var CompanyVideoRequests []models.CompanyVideoReq
	for _, domainCompanyVideo := range domainCompanyVideos {

		yearCE := domainCompanyVideo.CreatedAt.Year()
		yearBE := yearCE + 543

		CompanyVideoRequest := models.CompanyVideoReq{
			CompanyVideoName: domainCompanyVideo.CompanyVideoName,
			CoverVideo:       domainCompanyVideo.CoverVideo,
			CompanyVideoType: domainCompanyVideo.CompanyVideoType,
			CreatedAt:        fmt.Sprintf("%d", yearBE),
			Status:           domainCompanyVideo.Status,
		}
		CompanyVideoRequests = append(CompanyVideoRequests, CompanyVideoRequest)
	}

	return CompanyVideoRequests, nil
}

func (s *CompanyVideoService) UpdateCompanyVideoService(companyVideoID string, updatedFields map[string]interface{}) error {
	return s.CompanyVideoRepo.UpdateCompanyVideo(companyVideoID, updatedFields)
}

func (s *CompanyVideoService) UploadSignedUrlCoverVideo(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("CompanyVideo/CoverVideo/%s/%s", datePath, uniqueFileName)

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

func (s *CompanyVideoService) UploadSignedUrlImage(directory string, fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("%s/%s/%s", directory, datePath, uniqueFileName)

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

func (s *CompanyVideoService) DeleteOldImage(imageURL string) error {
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

func (s *CompanyVideoService) DeleteCompanyVideoService(companyVideoID string) error {
	if companyVideoID == "" {
		return errors.New("companyVideoID is required")
	}
	if _, err := uuid.Parse(companyVideoID); err != nil {
		return errors.New("invalid companyVideoID format")
	}

	if err := s.CompanyVideoRepo.DeleteCompanyVideo(companyVideoID); err != nil {
		logs.Error("CompanyVideoService.DeleteCompanyVideo: error deleting CompanyVideo", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete CompanyVideo: %w", err)
	}

	return nil
}
