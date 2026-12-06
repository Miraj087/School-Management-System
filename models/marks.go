package models

type Mark struct {
	ID         uint    `gorm:"primaryKey" json:"id"`
	StudentID  uint    `gorm:"not null;uniqueIndex:idx_mark" json:"student_id"`
	SubjectID  uint    `gorm:"not null;uniqueIndex:idx_mark" json:"subject_id"`
	ExamTypeID uint    `gorm:"not null;uniqueIndex:idx_mark" json:"exam_type_id"`
	YearID     uint    `gorm:"not null;uniqueIndex:idx_mark" json:"year_id"`
	Marks      float64 `json:"marks"`

	Student  Student  `gorm:"foreignKey:StudentID" json:"student"`
	Subject  Subject  `gorm:"foreignKey:SubjectID" json:"subject"`
	ExamType ExamType `gorm:"foreignKey:ExamTypeID" json:"exam_type"`
}
