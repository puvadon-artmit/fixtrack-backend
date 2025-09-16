package services

import (
	"backend/internal/core/domains"
	"backend/internal/core/models"
	ports "backend/internal/core/ports/repositories"
	servicesports "backend/internal/core/ports/services"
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
)

type CompanyNewservice struct {
	isrcompanyRepo ports.CompanyNewsRepository
	minioClient    *minio.Client
}

func NewCompanyNewservice(isrcompanyRepo ports.CompanyNewsRepository) servicesports.CompanyNewservice {
	minioClient, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.access_key"), viper.GetString("minio.secret_key"), ""),
		Secure: true,
	})
	if err != nil {
		log.Fatalf("failed to create MinIO client: %v", err)
	}

	return &CompanyNewservice{
		isrcompanyRepo: isrcompanyRepo,
		minioClient:    minioClient,
	}
}

func (s *CompanyNewservice) GenerateSignedUrl(filePath string) (string, error) {

	expires := time.Hour * 99

	signedURL, err := s.minioClient.PresignedGetObject(context.Background(), viper.GetString("minio.bucket_name"), filePath, expires, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL.String(), nil
}

func (s *CompanyNewservice) GetAllInsuranceCompanies() ([]models.CompanyNewsReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetAllCompanyNews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.CompanyNewsReq

	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "disable" {
			continue
		}

		filePath := domainRequest.CompanyNewsImage

		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		request := models.CompanyNewsReq{
			CompanyNewsID:    domainRequest.CompanyNewsID,
			CompanyNewsName:  domainRequest.CompanyNewsName,
			CompanyNewsType:  domainRequest.CompanyNewsType,
			CompanyNewsImage: fileURL,
			CreatedAt:        domainRequest.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *CompanyNewservice) GetCompanyNewsByNameService(name string) ([]models.CompanyNewsReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetCompanyNewsByName(name)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.CompanyNewsReq

	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "Disable" {
			continue
		}

		filePath := domainRequest.CompanyNewsImage
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		request := models.CompanyNewsReq{
			CompanyNewsID:    domainRequest.CompanyNewsID,
			CompanyNewsName:  domainRequest.CompanyNewsName,
			CompanyNewsType:  domainRequest.CompanyNewsType,
			CompanyContent:   domainRequest.CompanyContent,
			CompanyNewsImage: fileURL,
			CreatedAt:        domainRequest.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *CompanyNewservice) GetCompanyNewsByNameAndTypeService(name, newsType string) ([]models.CompanyNewsReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetCompanyNewsByNameAndType(name, newsType)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get company news by name and type")
	}

	var requests []models.CompanyNewsReq

	for _, domainRequest := range domainRequests {
		if domainRequest.Status == "Disable" {
			continue
		}

		filePath := domainRequest.CompanyNewsImage
		fileURL := fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), filePath)

		request := models.CompanyNewsReq{
			CompanyNewsID:    domainRequest.CompanyNewsID,
			CompanyNewsName:  domainRequest.CompanyNewsName,
			CompanyNewsType:  domainRequest.CompanyNewsType,
			CompanyContent:   domainRequest.CompanyContent,
			CompanyNewsImage: fileURL,
			CreatedAt:        domainRequest.CreatedAt.Format(time.RFC3339),
		}

		requests = append(requests, request)
	}

	// คืนค่าผลลัพธ์
	return requests, nil
}

func (s *CompanyNewservice) CreateCompanyNews(req models.CompanyNewsResp) error {
	newID := uuid.New()

	domainISR := domains.CompanyNews{
		CompanyNewsID:    newID.String(),
		CompanyNewsName:  req.CompanyNewsName,
		CompanyNewsType:  req.CompanyNewsType,
		CompanyNewsImage: req.CompanyNewsImage,
		DocumentLink:     req.DocumentLink,
		Status:           "activate",
	}

	err := s.isrcompanyRepo.CreateCompanyNews(&domainISR)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("failed to create insurance company: %w", err)
	}

	return nil
}

func (s *CompanyNewservice) GetCompanyNewsByType(CompanyNewsType string, page int) ([]models.CompanyNewsReq, error) {
	CompanyNews, err := s.isrcompanyRepo.GetCompanyNewsByType(CompanyNewsType, page)
	if err != nil {
		return nil, err
	}

	var requests []models.CompanyNewsReq
	for _, CompanyNews := range CompanyNews {
		if CompanyNews.Status == "Disable" {
			continue
		}

		signedUrl, err := s.GenerateSignedUrl(CompanyNews.CompanyNewsImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for CompanyNews image")
		}

		request := models.CompanyNewsReq{
			CompanyNewsName:  CompanyNews.CompanyNewsName,
			CompanyNewsType:  CompanyNews.CompanyNewsType,
			CompanyNewsImage: signedUrl,
			Status:           CompanyNews.Status,
			CreatedAt:        CompanyNews.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *CompanyNewservice) GetCompanyNewsByCompanyNewsTypeService(CompanyNewsType string) ([]models.CompanyNewsReq, error) {
	CompanyNews, err := s.isrcompanyRepo.GetCompanyNewsByTypeName(CompanyNewsType)
	if err != nil {
		return nil, err
	}
	var requests []models.CompanyNewsReq
	for _, CompanyNews := range CompanyNews {
		if CompanyNews.Status == "disable" {
			continue
		}

		imagePath := CompanyNews.CompanyNewsImage
		documentPath := CompanyNews.DocumentLink

		var fileURL string
		if imagePath != "" {
			fileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), imagePath)
		} else if documentPath != "" {
			fileURL = fmt.Sprintf("https://%s/%s/%s", viper.GetString("minio.endpoint"), viper.GetString("minio.bucket_name"), documentPath)
		}

		createdAt := CompanyNews.CreatedAt.Format("2006-01-02")

		request := models.CompanyNewsReq{
			CompanyNewsName:  CompanyNews.CompanyNewsName,
			CompanyNewsType:  CompanyNews.CompanyNewsType,
			DocumentLink:     fileURL,
			CompanyNewsImage: fileURL,
			CreatedAt:        createdAt,
		}
		requests = append(requests, request)
	}

	return requests, nil
}

func (s *CompanyNewservice) GetCompanyNewsByID(CompanyNewsID string) (*domains.CompanyNews, error) {
	CompanyNews, err := s.isrcompanyRepo.GetCompanyNewsByID(CompanyNewsID)
	if err != nil {
		return nil, fmt.Errorf("failed to get CompanyNews: %w", err)
	}
	return CompanyNews, nil
}

// func (s *CompanyNewservice) GetCompanyNewsByCompanyNewsName(CompanyNewsName string) ([]models.CompanyNewsReq, error) {
// 	CompanyNews, err := s.isrcompanyRepo.GetCompanyNewsByCompanyNewsName(CompanyNewsName)
// 	if err != nil {
// 		return nil, err
// 	}

// 	var requests []models.CompanyNewsReq
// 	for _, CompanyNews := range CompanyNews {
// 		signedUrl, err := s.GenerateSignedUrl(CompanyNews.CompanyNewsImage)
// 		if err != nil {
// 			logs.Error(err)
// 			return nil, errors.New("failed to generate signed URL for CompanyNews image")
// 		}

// 		contentTexts := []string{}
// 		for _, content := range CompanyNews.CompanyNewsName {
// 			textWithoutImages := content.CompanyContent

// 			// แทนที่ '\[' เป็น '[' และ '\]' เป็น ']'
// 			textWithoutImages = strings.Replace(textWithoutImages, "\\[", "[", -1)
// 			textWithoutImages = strings.Replace(textWithoutImages, "\\]", "]", -1)

// 			// แทนที่ '1\' เป็น '1'
// 			textWithoutImages = regexp.MustCompile(`(\d+)\\`).ReplaceAllString(textWithoutImages, "$1")

// 			// Regular Expression
// 			matches := regexp.MustCompile(`!\[Image \d+\]\((ISR/MediaContent/2024/content/[^\)]+(?:_[^\)]+)?)\)`).FindAllStringSubmatch(textWithoutImages, -1)
// 			if len(matches) == 0 {
// 				fmt.Println("No matches found.")
// 			} else {
// 				for _, match := range matches {
// 					fmt.Printf("Found image path: %s\n", match[1])
// 				}
// 			}

// 			// ทำการแทนที่ข้อความ
// 			for _, match := range matches {
// 				imagePath := match[1]
// 				fmt.Printf("Found image path: %s\n", imagePath)

// 				contentSignedUrl, err := s.GenerateSignedUrl(imagePath)
// 				if err != nil {
// 					logs.Error(err)
// 					return nil, errors.New("failed to generate signed URL for content image")
// 				}

// 				// แทนที่ path ภาพใน text
// 				textWithoutImages = strings.Replace(textWithoutImages, match[0], fmt.Sprintf("![Image](%s)", contentSignedUrl), 1)
// 			}

// 			contentTexts = append(contentTexts, textWithoutImages)
// 		}

// 		req := models.CompanyNewsReq{
// 			CompanyNewsName:  CompanyNews.CompanyNewsName,
// 			CompanyNewsType:  CompanyNews.CompanyNewsType,
// 			CompanyNewsImage: signedUrl,
// 			CreatedAt:        CompanyNews.CreatedAt.Format(time.RFC3339),
// 		}
// 		requests = append(requests, req)
// 	}

// 	return requests, nil
// }

func (s *CompanyNewservice) CountCompanyNewsByType(CompanyNewsType string) (int64, error) {
	count, err := s.isrcompanyRepo.CountCompanyNewsByType(CompanyNewsType)
	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *CompanyNewservice) UploadSignedUrlCompanyNewsFile(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("CompanyNews/%s/%s", datePath, uniqueFileName)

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

func (s *CompanyNewservice) UpdateCompanyNews(CompanyNewsID string, updatedFields map[string]interface{}) error {
	return s.isrcompanyRepo.UpdateCompanyNews(CompanyNewsID, updatedFields)
}

func (s *CompanyNewservice) DeleteOldImage(imageURL string) error {
	const useSSL = true

	minioClient, err := minio.New(viper.GetString("minio.endpoint"), &minio.Options{
		Creds:  credentials.NewStaticV4(viper.GetString("minio.accesskeyid"), viper.GetString("minio.secret"), ""),
		Secure: useSSL,
	})
	if err != nil {
		return fmt.Errorf("failed to create MinIO client: %w", err)
	}

	// ดึง bucket และ path ของรูปจาก URL
	bucketName := viper.GetString("minio.bucket_name")
	objectName := strings.TrimPrefix(imageURL, fmt.Sprintf("https://%s/%s/", viper.GetString("minio.endpoint"), bucketName))

	// ลบไฟล์เก่า
	err = minioClient.RemoveObject(context.Background(), bucketName, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete old image: %w", err)
	}
	return nil
}

func (s *CompanyNewservice) GetCompanyNewsConfigNames() ([]string, error) {
	CompanyNewsConfigNames := []string{"นำเสนอ", "ไลฟ์สไตล์", "เรื่องรถน่ารู้"}
	return CompanyNewsConfigNames, nil
}

func (s *CompanyNewservice) GetAllCompanyNewsAdmin() ([]models.CompanyNewsReq, error) {
	domainRequests, err := s.isrcompanyRepo.GetAllCompanyNews()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("failed to get all insurance companies")
	}

	var requests []models.CompanyNewsReq

	for _, domainRequest := range domainRequests {
		signedUrl, err := s.GenerateSignedUrl(domainRequest.CompanyNewsImage)
		if err != nil {
			logs.Error(err)
			return nil, errors.New("failed to generate signed URL for CompanyNews image")
		}

		request := models.CompanyNewsReq{
			CompanyNewsID:    domainRequest.CompanyNewsID,
			CompanyNewsName:  domainRequest.CompanyNewsName,
			CompanyNewsType:  domainRequest.CompanyNewsType,
			Status:           domainRequest.Status,
			CompanyNewsImage: signedUrl,
			CreatedAt:        domainRequest.CreatedAt.Format(time.RFC3339),
		}
		requests = append(requests, request)
	}

	return requests, nil
}
