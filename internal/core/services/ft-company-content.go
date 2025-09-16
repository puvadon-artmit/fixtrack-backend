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

type CompanyContentService struct {
	CompanyContentRepo repositorieports.CompanyContentRepository
}

func NewCompanyContentService(CompanyContentRepo repositorieports.CompanyContentRepository) serviceports.CompanyContentService {
	if CompanyContentRepo == nil {
		logs.Error("CompanyContentRepo is nil")
		return nil
	}
	return &CompanyContentService{
		CompanyContentRepo: CompanyContentRepo,
	}
}

func (s *CompanyContentService) CreateCompanyContentService(req models.CompanyContentResp) error {
	if s.CompanyContentRepo == nil {
		logs.Error("CompanyContentRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ CompanyContent ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()
	domainCompanyContent := domains.CompanyContent{
		CompanyContentID:     newID.String(),
		CompanyContentName:   req.CompanyContentName,
		CompanyContentDetail: req.CompanyContentDetail,
		CompanyContentImage:  req.CompanyContentImage,
		CompanyContentType:   req.CompanyContentType,
		LinkURL:              req.LinkURL,
		DisplayConditions:    req.DisplayConditions,
		Status:               "activate",
		CreatedAt:            req.CreatedAt,
	}

	err := s.CompanyContentRepo.CreateCompanyContent(&domainCompanyContent)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง CreateCompanyContent ได้: %w", err)
	}

	for _, contentImageResp := range req.ContentImages {
		contentImage := domains.ContentImage{
			ContentImageID:   uuid.New().String(),
			CompanyContentID: domainCompanyContent.CompanyContentID,
			ImageURL:         contentImageResp.ImageURL,
		}

		err := s.CompanyContentRepo.CreateContentImage(&contentImage)
		if err != nil {
			logs.Error(err)
			return fmt.Errorf("ไม่สามารถเพิ่มรูปภาพได้: %w", err)
		}
	}

	return nil
}

func (s *CompanyContentService) GetAllCompanyContentService() ([]models.CompanyContentReq, error) {
	domainCompanyContents, err := s.CompanyContentRepo.GetAllCompanyContent()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล CompanyContent ทั้งหมดได้")
	}

	var companyContentIDs []string
	for _, domainCompanyContent := range domainCompanyContents {
		companyContentIDs = append(companyContentIDs, domainCompanyContent.CompanyContentID)
	}

	contentImages, err := s.CompanyContentRepo.GetContentImagesByCompanyContentIDs(companyContentIDs)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูลรูปภาพทั้งหมดได้: %w", err)
	}

	contentImagesMap := make(map[string][]models.ContentImageReq)
	for _, contentImage := range contentImages {
		contentImageReq := models.ContentImageReq{
			ContentImageID:   contentImage.ContentImageID,
			CompanyContentID: contentImage.CompanyContentID,
			ImageURL:         contentImage.ImageURL,
		}
		contentImagesMap[contentImage.CompanyContentID] = append(contentImagesMap[contentImage.CompanyContentID], contentImageReq)
	}

	var companyContentRequests []models.CompanyContentReq
	for _, domainCompanyContent := range domainCompanyContents {
		filePath := domainCompanyContent.CompanyContentImage
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageRequests := contentImagesMap[domainCompanyContent.CompanyContentID]

		companyContentRequest := models.CompanyContentReq{
			CompanyContentID:     domainCompanyContent.CompanyContentID,
			CompanyContentName:   domainCompanyContent.CompanyContentName,
			CompanyContentDetail: domainCompanyContent.CompanyContentDetail,
			CompanyContentImage:  fileURL,
			CompanyContentType:   domainCompanyContent.CompanyContentType,
			LinkURL:              domainCompanyContent.LinkURL,
			DisplayConditions:    domainCompanyContent.DisplayConditions,
			Status:               domainCompanyContent.Status,
			CreatedAt:            domainCompanyContent.CreatedAt,
			CreatedAtStr:         domainCompanyContent.CreatedAt.Format("2006-01-02"),
			UpdatedAt:            domainCompanyContent.UpdatedAt,
			ContentImages:        contentImageRequests,
		}

		companyContentRequests = append(companyContentRequests, companyContentRequest)
	}

	return companyContentRequests, nil
}

func (s *CompanyContentService) GetCompanyContentByCompanyContentTypeService(companyContentType string) ([]models.CompanyContentReq, error) {
	domainCompanyContents, err := s.CompanyContentRepo.GetCompanyContentByCompanyContentType(companyContentType)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูล CompanyContent ที่มีประเภท %s ได้: %w", companyContentType, err)
	}

	var companyContentIDs []string
	for _, domainCompanyContent := range domainCompanyContents {
		companyContentIDs = append(companyContentIDs, domainCompanyContent.CompanyContentID)
	}

	contentImages, err := s.CompanyContentRepo.GetContentImagesByCompanyContentIDs(companyContentIDs)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูลรูปภาพทั้งหมดได้: %w", err)
	}

	contentImagesMap := make(map[string][]models.ContentImageReq)
	for _, contentImage := range contentImages {
		filePath := contentImage.ImageURL
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageReq := models.ContentImageReq{
			ContentImageID:   contentImage.ContentImageID,
			CompanyContentID: contentImage.CompanyContentID,
			ImageURL:         fileURL,
		}
		contentImagesMap[contentImage.CompanyContentID] = append(contentImagesMap[contentImage.CompanyContentID], contentImageReq)
	}

	var companyContentRequests []models.CompanyContentReq
	for _, domainCompanyContent := range domainCompanyContents {
		filePath := domainCompanyContent.CompanyContentImage
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageRequests := contentImagesMap[domainCompanyContent.CompanyContentID]

		companyContentRequest := models.CompanyContentReq{
			CompanyContentID:     domainCompanyContent.CompanyContentID,
			CompanyContentName:   domainCompanyContent.CompanyContentName,
			CompanyContentDetail: domainCompanyContent.CompanyContentDetail,
			CompanyContentImage:  fileURL,
			CompanyContentType:   domainCompanyContent.CompanyContentType,
			LinkURL:              domainCompanyContent.LinkURL,
			DisplayConditions:    domainCompanyContent.DisplayConditions,
			Status:               domainCompanyContent.Status,
			CreatedAt:            domainCompanyContent.CreatedAt,
			CreatedAtStr:         domainCompanyContent.CreatedAt.Format("2006-01-02"),
			UpdatedAt:            domainCompanyContent.UpdatedAt,
			ContentImages:        contentImageRequests,
		}

		companyContentRequests = append(companyContentRequests, companyContentRequest)
	}

	return companyContentRequests, nil
}

func (s *CompanyContentService) GetCompanyContentByLinkURLService(linkURL string) ([]models.CompanyContentReq, error) {
	domainCompanyContents, err := s.CompanyContentRepo.GetCompanyContentByLinkURL(linkURL)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูล CompanyContent ที่มีประเภท %s ได้: %w", linkURL, err)
	}

	var companyContentIDs []string
	for _, domainCompanyContent := range domainCompanyContents {
		companyContentIDs = append(companyContentIDs, domainCompanyContent.CompanyContentID)
	}

	contentImages, err := s.CompanyContentRepo.GetContentImagesByCompanyContentIDs(companyContentIDs)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูลรูปภาพทั้งหมดได้: %w", err)
	}

	contentImagesMap := make(map[string][]models.ContentImageReq)
	for _, contentImage := range contentImages {
		filePath := contentImage.ImageURL
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageReq := models.ContentImageReq{
			ContentImageID:   contentImage.ContentImageID,
			CompanyContentID: contentImage.CompanyContentID,
			ImageURL:         fileURL,
		}
		contentImagesMap[contentImage.CompanyContentID] = append(contentImagesMap[contentImage.CompanyContentID], contentImageReq)
	}

	var companyContentRequests []models.CompanyContentReq
	for _, domainCompanyContent := range domainCompanyContents {
		filePath := domainCompanyContent.CompanyContentImage
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageRequests := contentImagesMap[domainCompanyContent.CompanyContentID]

		companyContentRequest := models.CompanyContentReq{
			CompanyContentID:     domainCompanyContent.CompanyContentID,
			CompanyContentName:   domainCompanyContent.CompanyContentName,
			CompanyContentDetail: domainCompanyContent.CompanyContentDetail,
			LinkURL:              domainCompanyContent.LinkURL,
			CompanyContentImage:  fileURL,
			CompanyContentType:   domainCompanyContent.CompanyContentType,
			DisplayConditions:    domainCompanyContent.DisplayConditions,
			Status:               domainCompanyContent.Status,
			CreatedAt:            domainCompanyContent.CreatedAt,
			CreatedAtStr:         domainCompanyContent.CreatedAt.Format("2006-01-02"),
			UpdatedAt:            domainCompanyContent.UpdatedAt,
			ContentImages:        contentImageRequests,
		}

		companyContentRequests = append(companyContentRequests, companyContentRequest)
	}

	return companyContentRequests, nil
}

func (s *CompanyContentService) UpdateCompanyContentService(companyContentID string, updatedFields map[string]interface{}) error {
	return s.CompanyContentRepo.UpdateCompanyContent(companyContentID, updatedFields)
}

func (s *CompanyContentService) GetCompanyContentByIDService(companyContentID string) ([]models.CompanyContentReq, error) {
	domainCompanyContents, err := s.CompanyContentRepo.GetCompanyContentByID(companyContentID)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูล CompanyContent ที่มีประเภท %s ได้: %w", companyContentID, err)
	}

	var companyContentIDs []string
	for _, domainCompanyContent := range domainCompanyContents {
		companyContentIDs = append(companyContentIDs, domainCompanyContent.CompanyContentID)
	}

	contentImages, err := s.CompanyContentRepo.GetContentImagesByCompanyContentIDs(companyContentIDs)
	if err != nil {
		logs.Error(err)
		return nil, fmt.Errorf("ไม่สามารถดึงข้อมูลรูปภาพทั้งหมดได้: %w", err)
	}

	contentImagesMap := make(map[string][]models.ContentImageReq)
	for _, contentImage := range contentImages {
		filePath := contentImage.ImageURL
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageReq := models.ContentImageReq{
			ContentImageID:   contentImage.ContentImageID,
			CompanyContentID: contentImage.CompanyContentID,
			ImageURL:         fileURL,
		}
		contentImagesMap[contentImage.CompanyContentID] = append(contentImagesMap[contentImage.CompanyContentID], contentImageReq)
	}

	var companyContentRequests []models.CompanyContentReq
	for _, domainCompanyContent := range domainCompanyContents {
		filePath := domainCompanyContent.CompanyContentImage
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)
		contentImageRequests := contentImagesMap[domainCompanyContent.CompanyContentID]

		companyContentRequest := models.CompanyContentReq{
			CompanyContentID:     domainCompanyContent.CompanyContentID,
			CompanyContentName:   domainCompanyContent.CompanyContentName,
			CompanyContentDetail: domainCompanyContent.CompanyContentDetail,
			LinkURL:              domainCompanyContent.LinkURL,
			CompanyContentImage:  fileURL,
			CompanyContentType:   domainCompanyContent.CompanyContentType,
			DisplayConditions:    domainCompanyContent.DisplayConditions,
			Status:               domainCompanyContent.Status,
			CreatedAt:            domainCompanyContent.CreatedAt,
			CreatedAtStr:         domainCompanyContent.CreatedAt.Format("2006-01-02"),
			UpdatedAt:            domainCompanyContent.UpdatedAt,
			ContentImages:        contentImageRequests,
		}

		companyContentRequests = append(companyContentRequests, companyContentRequest)
	}

	return companyContentRequests, nil
}

func (s *CompanyContentService) UploadSignedUrlImage(directory string, fileName string, file io.Reader) (string, error) {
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

func (s *CompanyContentService) DeleteOldImage(imageURL string) error {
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

func (s *CompanyContentService) DeleteContentImageService(contentImageID string) error {
	contentImages, err := s.CompanyContentRepo.GetContentImagesByCompanyContentID(contentImageID)
	if err != nil {
		return fmt.Errorf("error retrieving content image: %w", err)
	}

	if len(contentImages) == 0 {
		return fmt.Errorf("no content image found with the given ID")
	}

	contentImage := contentImages[0]

	if contentImage.ImageURL == "" {
		return fmt.Errorf("imageURL is empty, cannot delete image from MinIO")
	}

	if err := s.DeleteOldImage(contentImage.ImageURL); err != nil {
		return fmt.Errorf("failed to delete old image from MinIO: %w", err)
	}

	if err := s.CompanyContentRepo.DeleteContentImage(contentImageID); err != nil {
		return fmt.Errorf("failed to delete image from database: %w", err)
	}

	return nil
}

func (s *CompanyContentService) CreateContentImageNewService(req models.ContentImageNewsResp) error {
	if s.CompanyContentRepo == nil {
		logs.Error("CompanyContentRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ ContentImageNews ไม่ได้ถูกตั้งค่า")
	}

	if req.CreatedAt.IsZero() {
		req.CreatedAt = time.Now()
	}

	newID := uuid.New()
	domainCompanyContent := domains.ContentImageNews{
		ContentImageNewsID: newID.String(),
		ImageURL:           req.ImageURL,
		CreatedAt:          req.CreatedAt,
	}

	err := s.CompanyContentRepo.CreateContentImageNews(&domainCompanyContent)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง CreateContentImageNews ได้: %w", err)
	}

	return nil
}

func (s *CompanyContentService) GetAllContentImageNewService() ([]models.ContentImageNewsReq, error) {
	domainCompanyContents, err := s.CompanyContentRepo.GetAllContentImageNews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล ContentImageNews ทั้งหมดได้")
	}

	var companyContentRequests []models.ContentImageNewsReq
	for _, domainCompanyContent := range domainCompanyContents {
		filePath := domainCompanyContent.ImageURL
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		companyContentRequest := models.ContentImageNewsReq{
			ContentImageNewsID: domainCompanyContent.ContentImageNewsID,
			ImageURL:           fileURL,
			CreatedAt:          domainCompanyContent.CreatedAt,
			UpdatedAt:          domainCompanyContent.UpdatedAt,
		}

		companyContentRequests = append(companyContentRequests, companyContentRequest)
	}

	return companyContentRequests, nil
}

func (s *CompanyContentService) DeleteCompanyContentService(CompanyContentID string) error {
	if CompanyContentID == "" {
		return errors.New("CompanyContentID is required")
	}
	if _, err := uuid.Parse(CompanyContentID); err != nil {
		return errors.New("invalid CompanyContentID format")
	}

	if err := s.CompanyContentRepo.DeleteCompanyContent(CompanyContentID); err != nil {
		logs.Error("CompanyContentService.DeleteCompanyContent: error deleting CompanyContent", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete CompanyContent: %w", err)
	}

	return nil
}
