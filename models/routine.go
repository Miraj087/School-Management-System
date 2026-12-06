package models

type ClassRoutine struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	ClassID   uint   `gorm:"not null;uniqueIndex:idx_class_routine" json:"class_id"`
	Day       string `gorm:"not null;uniqueIndex:idx_class_routine" json:"day"`
	StartTime string `gorm:"not null;uniqueIndex:idx_class_routine" json:"start_time"`
	EndTime   string `gorm:"not null" json:"end_time"`
	SubjectID uint   `gorm:"not null" json:"subject_id"`
	TeacherID uint   `gorm:"not null" json:"teacher_id"`

	Class   StudentClass `gorm:"foreignKey:ClassID" json:"class"`
	Subject Subject      `gorm:"foreignKey:SubjectID" json:"subject"`
	Teacher Teacher      `gorm:"foreignKey:TeacherID" json:"teacher"`
}
