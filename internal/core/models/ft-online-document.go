package models

import (
	"time"
)

type OnlineDocumentResp struct {
	OnlineDocumentID       string `json:"online_document_id"`
	OnlineDocumentName     string `json:"online_document_name"`
	OnlineDocumentCategory string `json:"online_document_category"`
	OnlineDocumentLink     string `json:"online_document_link"`
	DocumentLink           string `json:"document_link"`
	FileSize               string `json:"file_size"`
	Status                 string `json:"status"`
	CreatedAt              string `json:"created_at"`
}

type OnlineDocumenttReq struct {
	OnlineDocumentID       string    `json:"online_document_id"`
	OnlineDocumentName     string    `json:"online_document_name"`
	OnlineDocumentCategory string    `json:"online_document_category"`
	OnlineDocumentLink     string    `json:"online_document_link"`
	DocumentLink           string    `json:"document_link"`
	DocumentDownload       string    `json:"document_download"`
	FileSize               string    `json:"file_size"`
	Status                 string    `json:"status"`
	CreatedAt              string    `json:"created_at"`
	CreatedDoc             time.Time `json:"created_doc"`
}

type OnlineDocumentTimeReq struct {
	OnlineDocumentID       string    `json:"online_document_id"`
	OnlineDocumentName     string    `json:"online_document_name"`
	OnlineDocumentCategory string    `json:"online_document_category"`
	OnlineDocumentLink     string    `json:"online_document_link"`
	DocumentLink           string    `json:"document_link"`
	FileSize               string    `json:"file_size"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"created_at"`
}
