package models

type StudentClass struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

type StudentYear struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

type StudentGroup struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

type StudentShift struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

type ExamType struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
}

type Subject struct {
	ID   uint   `gorm:"primaryKey" json:"id"`
	Name string `gorm:"uniqueIndex;not null" json:"name"`
	Code string `json:"code"`
}

type AssignSubject struct {
	ID        uint         `gorm:"primaryKey" json:"id"`
	ClassID   uint         `gorm:"not null;uniqueIndex:idx_assign" json:"class_id"`
	SubjectID uint         `gorm:"not null;uniqueIndex:idx_assign" json:"subject_id"`
	FullMark  float64      `gorm:"default:100" json:"full_mark"`
	PassMark  float64      `gorm:"default:33" json:"pass_mark"`
	Class     StudentClass `gorm:"foreignKey:ClassID" json:"class"`
	Subject   Subject      `gorm:"foreignKey:SubjectID" json:"subject"`
}
