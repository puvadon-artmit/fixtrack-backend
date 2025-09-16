package models

type CompanyNewsResp struct {
	CompanyNewsID    string `json:"company_news_id"`
	CompanyNewsName  string `json:"company_news_name"`
	CompanyNewsType  string `json:"company_news_type"`
	CompanyContent   string `json:"company_content"`
	DocumentLink     string `json:"document_link"`
	CompanyNewsImage string `json:"company_news_image"`
	CreatedAt        string `json:"created_at"`
	Status           string `json:"status"`
}

type CompanyNewsReq struct {
	CompanyNewsID    string `json:"company_news_id"`
	CompanyNewsName  string `json:"company_news_name"`
	CompanyNewsType  string `json:"company_news_type"`
	CompanyContent   string `json:"company_content"`
	DocumentLink     string `json:"document_link"`
	CompanyNewsImage string `json:"company_news_image"`
	CreatedAt        string `json:"created_at"`
	Status           string `json:"status"`
}
