package models

type StudentCredential struct {
	ID        uint   `gorm:"primaryKey" json:"-"`
	StudentID uint   `gorm:"not null;uniqueIndex" json:"-"`
	Password  string `gorm:"not null" json:"-"`
}
