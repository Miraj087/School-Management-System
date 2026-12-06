package models

import "time"

type Teacher struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	UserID        uint      `gorm:"uniqueIndex;not null" json:"user_id"`
	EmployeeID    string    `gorm:"index" json:"employee_id"`
	Phone         string    `json:"phone"`
	Address       string    `json:"address"`
	Qualification string    `json:"qualification"`
	Department    string    `json:"department"`
	Designation   string    `json:"designation"`
	JoiningDate   string    `json:"joining_date"`
	Status        string    `gorm:"default:active" json:"status"`
	Bio           string    `json:"bio"`
	CreatedAt     time.Time `json:"created_at"`

	User        User                `gorm:"foreignKey:UserID" json:"user"`
	Assignments []TeacherAssignment `gorm:"foreignKey:TeacherID" json:"assignments,omitempty"`
}

type TeacherAssignment struct {
	ID        uint  `gorm:"primaryKey" json:"id"`
	TeacherID uint  `gorm:"not null;uniqueIndex:idx_teacher_assignment" json:"teacher_id"`
	ClassID   uint  `gorm:"not null;uniqueIndex:idx_teacher_assignment" json:"class_id"`
	SubjectID uint  `gorm:"not null;uniqueIndex:idx_teacher_assignment" json:"subject_id"`
	GroupID   *uint `json:"group_id"`
	ShiftID   *uint `json:"shift_id"`

	Teacher Teacher       `gorm:"foreignKey:TeacherID" json:"-"`
	Class   StudentClass  `gorm:"foreignKey:ClassID" json:"class"`
	Subject Subject       `gorm:"foreignKey:SubjectID" json:"subject"`
	Group   *StudentGroup `gorm:"foreignKey:GroupID" json:"group"`
	Shift   *StudentShift `gorm:"foreignKey:ShiftID" json:"shift"`
}
