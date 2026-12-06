package models

import "time"

type Student struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	Name               string    `gorm:"not null" json:"name" binding:"required"`
	FatherName         string    `json:"father_name"`
	MotherName         string    `json:"mother_name"`
	GuardianBloodGroup string    `json:"guardian_blood_group"`
	Mobile             string    `json:"mobile"`
	Address            string    `json:"address"`
	Gender             string    `json:"gender"`
	DOB                string    `json:"dob"`
	Roll               int       `json:"roll"`
	StudentID          string    `gorm:"uniqueIndex" json:"student_id"`
	ClassID            uint      `gorm:"not null" json:"class_id" binding:"required"`
	YearID             uint      `gorm:"not null" json:"year_id" binding:"required"`
	GroupID            *uint     `json:"group_id"`
	ShiftID            uint      `gorm:"not null" json:"shift_id" binding:"required"`
	AdmissionDate      string    `json:"admission_date"`
	Status             string    `gorm:"default:active" json:"status"`
	CreatedAt          time.Time `json:"created_at"`

	Class StudentClass  `gorm:"foreignKey:ClassID" json:"class"`
	Year  StudentYear   `gorm:"foreignKey:YearID" json:"year"`
	Group *StudentGroup `gorm:"foreignKey:GroupID" json:"group"`
	Shift StudentShift  `gorm:"foreignKey:ShiftID" json:"shift"`
}
