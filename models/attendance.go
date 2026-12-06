package models

import "time"

type Attendance struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	StudentID uint      `gorm:"not null;uniqueIndex:idx_attendance" json:"student_id"`
	ClassID   uint      `gorm:"not null" json:"class_id"`
	Date      string    `gorm:"not null;uniqueIndex:idx_attendance" json:"date"`
	Status    string    `gorm:"not null" json:"status"`
	Remarks   string    `json:"remarks"`
	CreatedAt time.Time `json:"created_at"`

	Student Student      `gorm:"foreignKey:StudentID" json:"student"`
	Class   StudentClass `gorm:"foreignKey:ClassID" json:"class"`
}
