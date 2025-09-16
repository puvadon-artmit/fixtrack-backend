package domains

type ExecutiveBoard struct {
	ExecutiveBoardID       string  `gorm:"type:uuid;primaryKey"`
	NameExecutive          string  `gorm:"column:name_executive"`
	Position               string  `gorm:"column:position"`
	ImageExecutive         string  `gorm:"column:image_executive"`
	AppointmentDate        string  `gorm:"column:appointment_date"`
	Age                    int     `gorm:"column:age"`
	EducationQualification string  `gorm:"column:education_qualification"`
	TrainingHistory        string  `gorm:"column:training_history"`
	ShareholdingPercentage float64 `gorm:"column:shareholding_percentage"`
	FamilyRelations        string  `gorm:"column:family_relations"`
	WorkExperience         string  `gorm:"column:work_experience"`
	OtherOrganizations     string  `gorm:"column:other_organizations"`
	Status                 string  `gorm:"column:status"`
}
