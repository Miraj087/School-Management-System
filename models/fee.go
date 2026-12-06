package models

import "time"

type StudentFee struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	StudentID  uint      `gorm:"not null;uniqueIndex:idx_student_fee" json:"student_id"`
	Title      string    `gorm:"not null;uniqueIndex:idx_student_fee" json:"title"`
	Period     string    `gorm:"not null;uniqueIndex:idx_student_fee" json:"period"`
	Amount     float64   `gorm:"not null" json:"amount"`
	PaidAmount float64   `gorm:"not null;default:0" json:"paid_amount"`
	CreatedAt  time.Time `json:"created_at"`

	Student Student `gorm:"foreignKey:StudentID" json:"student"`
}
