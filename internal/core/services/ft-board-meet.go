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

type BoardMeetService struct {
	BoardMeetRepo repositorieports.BoardMeetRepository
}

func NewBoardMeetService(BoardMeetRepo repositorieports.BoardMeetRepository) serviceports.BoardMeetService {
	if BoardMeetRepo == nil {
		return nil
	}
	return &BoardMeetService{
		BoardMeetRepo: BoardMeetRepo,
	}
}

func (s *BoardMeetService) CreateBoardMeetService(req models.BoardMeetResp) error {
	if s.BoardMeetRepo == nil {
		logs.Error("BoardMeetRepo is nil")
		return fmt.Errorf("repository สำหรับการจัดการ BoardMeet ไม่ได้ถูกตั้งค่า")
	}

	newID := uuid.New()
	BoardMeet := domains.BoardMeet{
		BoardMeetID:     newID.String(),
		MeetingName:     req.MeetingName,
		MeetingCategory: req.MeetingCategory,
		DocumentLink:    req.DocumentLink,
		Year:            req.Year,
		FileSize:        req.FileSize,
		Status:          "activate",
	}

	err := s.BoardMeetRepo.CreateBoardMeet(&BoardMeet)
	if err != nil {
		logs.Error(err)
		return fmt.Errorf("ไม่สามารถสร้าง BoardMeet ได้: %w", err)
	}

	return nil
}

func (s *BoardMeetService) GetAllBoardMeetservice() ([]models.BoardMeettReq, error) {
	domainBoardMeets, err := s.BoardMeetRepo.GetAllBoardMeet()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล BoardMeet ทั้งหมดได้")
	}

	var BoardMeetRequests []models.BoardMeettReq
	for _, domainBoardMeet := range domainBoardMeets {
		if domainBoardMeet.Status == "disable" {
			continue
		}
		filePath := domainBoardMeet.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		if domainBoardMeet.Status == "disable" {
			continue
		}

		yearCE := domainBoardMeet.CreatedAt.Year()
		yearBE := yearCE + 543

		BoardMeetRequest := models.BoardMeettReq{
			MeetingName:     domainBoardMeet.MeetingName,
			DocumentLink:    fileURL,
			MeetingCategory: domainBoardMeet.MeetingCategory,
			Year:            domainBoardMeet.Year,
			FileSize:        domainBoardMeet.FileSize,
			CreatedAt:       fmt.Sprintf("%d", yearBE),
			Status:          domainBoardMeet.Status,
		}
		BoardMeetRequests = append(BoardMeetRequests, BoardMeetRequest)
	}

	return BoardMeetRequests, nil
}

func (s *BoardMeetService) GetBoardMeetByTypeBoardMeetService(typeBoardMeet string) ([]models.BoardMeettReq, error) {
	domainBoardMeets, err := s.BoardMeetRepo.GetBoardMeetByTypeBoardMeet(typeBoardMeet)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล BoardMeet ทั้งหมดได้")
	}

	var BoardMeetRequests []models.BoardMeettReq
	for _, domainBoardMeet := range domainBoardMeets {
		filePath := domainBoardMeet.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		yearCE := domainBoardMeet.CreatedAt.Year()
		yearBE := yearCE + 543

		BoardMeetRequest := models.BoardMeettReq{
			MeetingName:     domainBoardMeet.MeetingName,
			DocumentLink:    fileURL,
			MeetingCategory: domainBoardMeet.MeetingCategory,
			Year:            domainBoardMeet.Year,
			CreatedAt:       fmt.Sprintf("%d", yearBE),
			Status:          domainBoardMeet.Status,
		}
		BoardMeetRequests = append(BoardMeetRequests, BoardMeetRequest)
	}

	return BoardMeetRequests, nil
}

func (s *BoardMeetService) GetAllBoardMeetAdminService() ([]models.BoardMeetAdminReq, error) {
	domainBoardMeets, err := s.BoardMeetRepo.GetAllBoardMeet()
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล BoardMeet ทั้งหมดได้")
	}

	var BoardMeetRequests []models.BoardMeetAdminReq
	for _, domainBoardMeet := range domainBoardMeets {
		filePath := domainBoardMeet.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		BoardMeetRequest := models.BoardMeetAdminReq{
			BoardMeetID:     domainBoardMeet.BoardMeetID,
			MeetingName:     domainBoardMeet.MeetingName,
			DocumentLink:    fileURL,
			MeetingCategory: domainBoardMeet.MeetingCategory,
			FileSize:        domainBoardMeet.FileSize,
			Year:            domainBoardMeet.Year,
			CreatedAt:       domainBoardMeet.CreatedAt,
			Status:          domainBoardMeet.Status,
		}
		BoardMeetRequests = append(BoardMeetRequests, BoardMeetRequest)
	}

	return BoardMeetRequests, nil
}

func (s *BoardMeetService) GetBoardMeetByIDService(boardMeetID string) ([]models.BoardMeetAdminReq, error) {
	domainBoardMeets, err := s.BoardMeetRepo.GetBoardMeetByID(boardMeetID)
	if err != nil {
		logs.Error(err)
		return nil, errors.New("ไม่สามารถดึงข้อมูล BoardMeet ทั้งหมดได้")
	}

	var BoardMeetRequests []models.BoardMeetAdminReq
	for _, domainBoardMeet := range domainBoardMeets {
		filePath := domainBoardMeet.DocumentLink
		fileURL := fmt.Sprintf("https://%s/%s/%s",
			viper.GetString("minio.endpoint"),
			viper.GetString("minio.bucket_name"),
			filePath,
		)

		BoardMeetRequest := models.BoardMeetAdminReq{
			BoardMeetID:     domainBoardMeet.BoardMeetID,
			MeetingName:     domainBoardMeet.MeetingName,
			DocumentLink:    fileURL,
			MeetingCategory: domainBoardMeet.MeetingCategory,
			FileSize:        domainBoardMeet.FileSize,
			Year:            domainBoardMeet.Year,
			CreatedAt:       domainBoardMeet.CreatedAt,
			Status:          domainBoardMeet.Status,
		}
		BoardMeetRequests = append(BoardMeetRequests, BoardMeetRequest)
	}

	return BoardMeetRequests, nil
}

func (s *BoardMeetService) UpdateBoardMeetService(boardMeetID string, updatedFields map[string]interface{}) error {
	return s.BoardMeetRepo.UpdateBoardMeet(boardMeetID, updatedFields)
}

func (s *BoardMeetService) UploadSignedUrlBoardMeet(fileName string, file io.Reader) (string, error) {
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
	filePath := fmt.Sprintf("BoardMeet/%s/%s", datePath, uniqueFileName)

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

func (s *BoardMeetService) DeleteOldfile(fileURL string) error {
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

func (s *BoardMeetService) DeleteBoardMeetService(BoardMeetID string) error {
	if BoardMeetID == "" {
		return errors.New("BoardMeetID is required")
	}
	if _, err := uuid.Parse(BoardMeetID); err != nil {
		return errors.New("invalid BoardMeetID format")
	}

	if err := s.BoardMeetRepo.DeleteBoardMeet(BoardMeetID); err != nil {
		logs.Error("BoardMeetService.DeleteBoardMeet: error deleting BoardMeet", zap.String("error", err.Error()))
		return fmt.Errorf("failed to delete BoardMeet: %w", err)
	}

	return nil
}
