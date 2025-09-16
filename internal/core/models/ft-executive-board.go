package models

type ExecutiveBoardResp struct {
	ExecutiveBoardID       string  `json:"executive_board_id"`
	NameExecutive          string  `json:"name_executive"`
	Position               string  `json:"position"`
	ImageExecutive         string  `json:"image_executive"`
	AppointmentDate        string  `json:"appointment_date"`        // วันที่ได้รับแต่งตั้งเป็นกรรมการ
	Age                    int     `json:"age"`                     // อายุ
	EducationQualification string  `json:"education_qualification"` // คุณวุฒิทางการศึกษา
	TrainingHistory        string  `json:"training_history"`        // ประวัติการอบรม
	ShareholdingPercentage float64 `json:"shareholding_percentage"` // สัดส่วนการถือหุ้นในบริษัท
	FamilyRelations        string  `json:"family_relations"`        // ความสัมพันธ์ทางครอบครัวระหว่างกรรมการและผู้บริหาร
	WorkExperience         string  `json:"work_experience"`         // ประสบการณ์การทำงาน
	OtherOrganizations     string  `json:"other_organizations"`     // ประสบการณ์การทำงาน/หน่วยงานอื่น
	Status                 string  `json:"status"`
}

type ExecutiveBoardtReq struct {
	ExecutiveBoardID       string  `json:"executive_board_id"`
	NameExecutive          string  `json:"name_executive"`
	Position               string  `json:"position"`
	ImageExecutive         string  `json:"image_executive"`
	AppointmentDate        string  `json:"appointment_date"`        // วันที่ได้รับแต่งตั้งเป็นกรรมการ
	Age                    int     `json:"age"`                     // อายุ
	EducationQualification string  `json:"education_qualification"` // คุณวุฒิทางการศึกษา
	TrainingHistory        string  `json:"training_history"`        // ประวัติการอบรม
	ShareholdingPercentage float64 `json:"shareholding_percentage"` // สัดส่วนการถือหุ้นในบริษัท
	FamilyRelations        string  `json:"family_relations"`        // ความสัมพันธ์ทางครอบครัวระหว่างกรรมการและผู้บริหาร
	WorkExperience         string  `json:"work_experience"`         // ประสบการณ์การทำงาน
	OtherOrganizations     string  `json:"other_organizations"`     // ประสบการณ์การทำงาน/หน่วยงานอื่น
	Status                 string  `json:"status"`
}
