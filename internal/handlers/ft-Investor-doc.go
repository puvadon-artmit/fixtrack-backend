package handlers

import (
	"archive/zip"
	"backend/internal/core/models"
	services "backend/internal/core/ports/services"
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type InvestorDocHandler struct {
	InvestorDocSrv services.InvestorDocService
}

func NewInvestorDocHandler(InvestorDocSrv services.InvestorDocService) *InvestorDocHandler {
	return &InvestorDocHandler{InvestorDocSrv: InvestorDocSrv}
}

func (h *InvestorDocHandler) GetAllInvestorDocsHandler(c *fiber.Ctx) error {
	investorDocs, err := h.InvestorDocSrv.GetAllInvestorDocService()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	groupedDocs := make(map[int64]map[string][]map[string]string)
	for _, doc := range investorDocs {
		year := doc.Year

		if _, exists := groupedDocs[year]; !exists {
			groupedDocs[year] = map[string][]map[string]string{
				"firstGroup":  {},
				"secondGroup": {},
				"report":      {},
				"documents":   {},
			}
		}

		fileInfo := map[string]string{
			"fileName": doc.InvestorDocName,
			"fileSize": doc.FileSize,
		}

		switch doc.TypeDocument {
		case "งบการเงิน":
			groupedDocs[year]["firstGroup"] = append(groupedDocs[year]["firstGroup"], fileInfo)
		case "คำอธิบายและการวิเคราะห์ของฝ่ายจัดการ":
			groupedDocs[year]["secondGroup"] = append(groupedDocs[year]["secondGroup"], fileInfo)
		case "แบบ 56-1 One Report":
			groupedDocs[year]["report"] = append(groupedDocs[year]["report"], fileInfo)
		default:
			groupedDocs[year]["documents"] = append(groupedDocs[year]["documents"], fileInfo)
		}
	}

	var years []int64
	for year := range groupedDocs {
		years = append(years, year)
	}
	sort.Slice(years, func(i, j int) bool {
		return years[i] < years[j]
	})

	for _, groups := range groupedDocs {
		sort.SliceStable(groups["firstGroup"], func(i, j int) bool {
			return groups["firstGroup"][i]["fileName"] < groups["firstGroup"][j]["fileName"]
		})
		sort.SliceStable(groups["secondGroup"], func(i, j int) bool {
			return groups["secondGroup"][i]["fileName"] < groups["secondGroup"][j]["fileName"]
		})
		sort.SliceStable(groups["report"], func(i, j int) bool {
			return groups["report"][i]["fileName"] < groups["report"][j]["fileName"]
		})
		sort.SliceStable(groups["documents"], func(i, j int) bool {
			return groups["documents"][i]["fileName"] < groups["documents"][j]["fileName"]
		})
	}

	var response []map[string]interface{}
	for _, year := range years {
		groups := groupedDocs[year]
		response = append(response, map[string]interface{}{
			"year":        year,
			"firstGroup":  groups["firstGroup"],
			"secondGroup": groups["secondGroup"],
			"report":      groups["report"],
			"documents":   groups["documents"],
		})
	}

	return c.Status(fiber.StatusOK).JSON(response)
}

func (h *InvestorDocHandler) GetAllInvestorDocAdminHandler(c *fiber.Ctx) error {
	InvestorDoc, err := h.InvestorDocSrv.GetAllInvestorDocService()
	if err != nil {
		log.Println("Error fetching :", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to fetch  data",
		})
	}
	return c.JSON(InvestorDoc)
}

func (h *InvestorDocHandler) GetInvestorDocByIDHandler(c *fiber.Ctx) error {
	investorDocID := c.Params("investor_doc_id")
	if investorDocID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "กรุณาระบุ investor_doc_id"})
	}

	contents, err := h.InvestorDocSrv.GetInvestorDocByIDService(investorDocID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(contents)
}

func (h *InvestorDocHandler) GetInvestorDocsZipHandler(c *fiber.Ctx) error {
	name := c.Query("investor_doc_name", "")
	docType := c.Query("type_document", "")
	yearStr := c.Query("year", "")

	var years []int64
	if yearStr != "" {
		yearStrings := strings.Split(yearStr, ",")
		for _, y := range yearStrings {
			parsedYear, err := strconv.ParseInt(strings.TrimSpace(y), 10, 64)
			if err != nil {
				log.Println("Error parsing year:", err)
				return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
					"status":  "error",
					"message": "Invalid year format",
				})
			}
			years = append(years, parsedYear)
		}
	}

	investorDocs, err := h.InvestorDocSrv.GetInvestorDocsFilterService(name, docType, years)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
		})
	}

	buf := new(bytes.Buffer)
	zipWriter := zip.NewWriter(buf)

	for _, doc := range investorDocs {
		fileExt := filepath.Ext(doc.DocumentLink)
		fileNameWithoutExt := strings.TrimSuffix(filepath.Base(doc.DocumentLink), fileExt)
		fileName := fmt.Sprintf("investor_%d_%s%s", doc.Year, fileNameWithoutExt, fileExt)

		fileWriter, err := zipWriter.Create(fileName)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Error creating file in zip",
			})
		}

		resp, err := http.Get(doc.DocumentLink)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Error downloading file",
			})
		}
		defer resp.Body.Close()

		_, err = io.Copy(fileWriter, resp.Body)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Error writing file to zip",
			})
		}
	}

	err = zipWriter.Close()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Error closing zip writer",
		})
	}

	c.Set("Content-Type", "application/zip")
	c.Set("Content-Disposition", `attachment; filename="investor_docs.zip"`)

	return c.Send(buf.Bytes())
}

func (h *InvestorDocHandler) CreateInvestorDocHandler(c *fiber.Ctx) error {
	file, err := c.FormFile("DocumentLink")
	if err != nil {
		log.Println("Error receiving file:", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "InvestorDoc file is required",
		})
	}

	fileData, err := file.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to read InvestorDoc file",
		})
	}
	defer fileData.Close()

	InvestorDocURL, err := h.InvestorDocSrv.UploadSignedUrlInvestorDoc(file.Filename, fileData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to upload InvestorDoc",
		})
	}

	yearStr := c.FormValue("Year")
	year, err := strconv.ParseInt(yearStr, 10, 64)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Invalid year format",
		})
	}

	fileSizeKB := float64(file.Size) / 1024
	fileSizeMB := fileSizeKB / 1024

	var fileSizeFormatted string
	if fileSizeMB >= 1 {
		fileSizeFormatted = fmt.Sprintf("%.2f MB", fileSizeMB)
	} else {
		fileSizeFormatted = fmt.Sprintf("%.2f KB", fileSizeKB)
	}

	InvestorDocResp := models.InvestorDocResp{
		InvestorDocID:   uuid.New().String(),
		InvestorDocName: c.FormValue("InvestorDocName"),
		DocumentLink:    InvestorDocURL,
		TypeDocument:    c.FormValue("TypeDocument"),
		FileSize:        fileSizeFormatted,
		Year:            year,
	}

	err = h.InvestorDocSrv.CreateInvestorDocService(InvestorDocResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to create executive board",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "investor doc board created successfully",
	})
}

func (h *InvestorDocHandler) UpdateDocumentHandler(c *fiber.Ctx) error {
	InvestorDocID := c.Params("investor_doc_id")

	InvestorDocName := c.FormValue("InvestorDocName")
	DocumentLink := c.FormValue("DocumentLink")
	TypeDocument := c.FormValue("TypeDocument")
	Year := c.FormValue("Year")
	Status := c.FormValue("Status")

	Content, err := h.InvestorDocSrv.GetInvestorDocByIDService(InvestorDocID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to retrieve Content",
		})
	}

	updatedFields := map[string]interface{}{}
	if InvestorDocName != "" {
		updatedFields["InvestorDocName"] = InvestorDocName
	}
	if DocumentLink != "" {
		updatedFields["DocumentLink"] = DocumentLink
	}
	if TypeDocument != "" {
		updatedFields["TypeDocument"] = TypeDocument
	}
	if Year != "" {
		updatedFields["Year"] = Year
	}
	if Status != "" {
		updatedFields["Status"] = Status
	}

	file, err := c.FormFile("DocumentLink")
	if err == nil {
		fileData, err := file.Open()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to read file",
			})
		}
		defer fileData.Close()

		fileSizeKB := float64(file.Size) / 1024
		fileSizeMB := fileSizeKB / 1024

		var fileSizeFormatted string
		if fileSizeMB >= 1 {
			fileSizeFormatted = fmt.Sprintf("%.2f MB", fileSizeMB)
		} else {
			fileSizeFormatted = fmt.Sprintf("%.2f KB", fileSizeKB)
		}

		updatedFields["FileSize"] = fileSizeFormatted

		if len(Content) > 0 && Content[0].DocumentLink != "" {
			if err := h.InvestorDocSrv.DeleteOldFile(Content[0].DocumentLink); err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"message": "Failed to delete old file",
				})
			}
		}

		imageURL, err := h.InvestorDocSrv.UploadSignedUrlInvestorDoc(file.Filename, fileData)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to upload file",
			})
		}
		updatedFields["DocumentLink"] = imageURL
	}

	err = h.InvestorDocSrv.UpdateInvestorDocService(InvestorDocID, updatedFields)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "investor doc updated successfully",
	})
}

func (h *InvestorDocHandler) DeleteInvestorDocHandler(c *fiber.Ctx) error {
	InvestorDocID := c.Params("investor_doc_id")
	if InvestorDocID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "InvestorDocID is required",
		})
	}

	InvestorDoc, err := h.InvestorDocSrv.GetInvestorDocByIDService(InvestorDocID)
	if err != nil || len(InvestorDoc) == 0 {
		log.Println("Error retrieving InvestorDoc:", err)
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": "InvestorDoc not found",
			"error":   "no InvestorDoc data",
		})
	}

	Document := InvestorDoc[0]

	if Document.DocumentLink != "" {
		err = h.InvestorDocSrv.DeleteOldFile(Document.DocumentLink)
		if err != nil {
			log.Println("Error deleting image from MinIO:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": "Failed to delete image",
				"error":   err.Error(),
			})
		}
	}

	err = h.InvestorDocSrv.DeleteInvestorDocService(InvestorDocID)
	if err != nil {
		log.Println("Error deleting InvestorDoc:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete InvestorDoc",
			"error":   err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "InvestorDoc deleted successfully",
	})
}
