package controllers

import (
	"errors"
	"net/http"
	"time"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type attendanceEntry struct {
	StudentID uint   `json:"student_id" binding:"required"`
	Status    string `json:"status" binding:"required"`
	Remarks   string `json:"remarks"`
}

type attendanceInput struct {
	Date    string            `json:"date" binding:"required"`
	ClassID uint              `json:"class_id" binding:"required"`
	Entries []attendanceEntry `json:"entries" binding:"required,min=1"`
}

func EnterAttendance(c *gin.Context) {
	var in attendanceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date, class_id  entries "})
		return
	}
	if _, err := time.Parse("2006-01-02", in.Date); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "date format YYYY-MM-DD  "})
		return
	}
	if c.GetString("role") == "teacher" {
		var teacher models.Teacher
		if err := config.DB.Where("user_id = ?", c.GetUint("user_id")).First(&teacher).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "teacher profile  "})
			return
		}
		var count int64
		config.DB.Model(&models.TeacherAssignment{}).
			Where("teacher_id = ? AND class_id = ?", teacher.ID, in.ClassID).
			Count(&count)
		if count == 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": " class- attendance   "})
			return
		}
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		for _, entry := range in.Entries {
			status := entry.Status
			if status != "present" && status != "absent" && status != "late" && status != "leave" {
				return errors.New("invalid attendance status")
			}

			var student models.Student
			if err := tx.First(&student, entry.StudentID).Error; err != nil {
				return err
			}
			if student.ClassID != in.ClassID {
				return errors.New("student is outside this class")
			}

			var attendance models.Attendance
			result := tx.Where("student_id = ? AND date = ?", entry.StudentID, in.Date).First(&attendance)
			if result.Error == nil {
				attendance.Status = status
				attendance.Remarks = entry.Remarks
				if err := tx.Save(&attendance).Error; err != nil {
					return err
				}
			} else if result.Error == gorm.ErrRecordNotFound {
				attendance = models.Attendance{
					StudentID: entry.StudentID,
					ClassID:   in.ClassID,
					Date:      in.Date,
					Status:    status,
					Remarks:   entry.Remarks,
				}
				if err := tx.Create(&attendance).Error; err != nil {
					return err
				}
			} else {
				return result.Error
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "attendance save । status present, absent, late  leave "})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "attendance save "})
}

func ListAttendance(c *gin.Context) {
	var attendance []models.Attendance
	q := config.DB.Preload("Student").Preload("Class")
	if date := c.Query("date"); date != "" {
		q = q.Where("date = ?", date)
	}
	if classID := c.Query("class_id"); classID != "" {
		q = q.Where("class_id = ?", classID)
	}
	if studentID := c.Query("student_id"); studentID != "" {
		q = q.Where("student_id = ?", studentID)
	}
	q.Order("date DESC, id").Find(&attendance)
	c.JSON(http.StatusOK, attendance)
}
