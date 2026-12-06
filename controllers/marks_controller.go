package controllers

import (
	"errors"
	"net/http"
	"strings"

	"school-management/config"
	"school-management/models"
	"school-management/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type markEntry struct {
	StudentID   uint    `json:"student_id"`
	StudentCode string  `json:"student_code"`
	Marks       float64 `json:"marks"`
}

type markEntryInput struct {
	ExamTypeID uint        `json:"exam_type_id" binding:"required"`
	YearID     uint        `json:"year_id" binding:"required"`
	SubjectID  uint        `json:"subject_id" binding:"required"`
	Entries    []markEntry `json:"entries" binding:"required,min=1"`
}

func EnterMarks(c *gin.Context) {
	var in markEntryInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "exam_type_id, year_id, subject_id, and entries are required"})
		return
	}
	students := make([]models.Student, len(in.Entries))
	for i, e := range in.Entries {
		if e.Marks < 0 || e.Marks > 100 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "marks must be between 0 and 100"})
			return
		}
		studentQuery := config.DB
		if studentCode := strings.TrimSpace(e.StudentCode); studentCode != "" {
			studentQuery = studentQuery.Where("student_id = ?", studentCode)
		} else if e.StudentID != 0 {
			studentQuery = studentQuery.First(&students[i], e.StudentID)
			if studentQuery.Error != nil {
				if errors.Is(studentQuery.Error, gorm.ErrRecordNotFound) {
					c.JSON(http.StatusBadRequest, gin.H{"error": "student not found"})
				} else {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load student"})
				}
				return
			}
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "student_code or student_id is required"})
			return
		}
		if students[i].ID == 0 {
			if err := studentQuery.First(&students[i]).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					c.JSON(http.StatusBadRequest, gin.H{"error": "student not found"})
				} else {
					c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load student"})
				}
				return
			}
		}
		if c.GetString("role") == "teacher" {
			if !teacherCanEnterMark(c.GetUint("user_id"), students[i], in.SubjectID) {
				c.JSON(http.StatusForbidden, gin.H{"error": "teacher is not assigned to this student's class and subject"})
				return
			}
		}
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		for i, e := range in.Entries {
			var m models.Mark
			res := tx.Where("student_id = ? AND subject_id = ? AND exam_type_id = ? AND year_id = ?",
				students[i].ID, in.SubjectID, in.ExamTypeID, in.YearID).First(&m)

			if res.Error == nil {
				m.Marks = e.Marks
				if err := tx.Save(&m).Error; err != nil {
					return err
				}
			} else if errors.Is(res.Error, gorm.ErrRecordNotFound) {
				m = models.Mark{
					StudentID:  students[i].ID,
					SubjectID:  in.SubjectID,
					ExamTypeID: in.ExamTypeID,
					YearID:     in.YearID,
					Marks:      e.Marks,
				}
				if err := tx.Create(&m).Error; err != nil {
					return err
				}
			} else {
				return res.Error
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save marks"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "marks saved"})
}

type markUpdateInput struct {
	Marks float64 `json:"marks"`
}

func UpdateMark(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var in markUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil || in.Marks < 0 || in.Marks > 100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "       "})
		return
	}
	var m models.Mark
	if err := config.DB.First(&m, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": " "})
		return
	}
	if c.GetString("role") == "teacher" {
		var student models.Student
		if err := config.DB.First(&student, m.StudentID).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "  "})
			return
		}
		if !teacherCanEnterMark(c.GetUint("user_id"), student, m.SubjectID) {
			c.JSON(http.StatusForbidden, gin.H{"error": "  update   "})
			return
		}
	}
	config.DB.Model(&m).Update("marks", in.Marks)
	c.JSON(http.StatusOK, m)
}

func teacherCanEnterMark(userID uint, student models.Student, subjectID uint) bool {
	var teacher models.Teacher
	if err := config.DB.Where("user_id = ?", userID).First(&teacher).Error; err != nil {
		return false
	}

	q := config.DB.Model(&models.TeacherAssignment{}).
		Where("teacher_id = ? AND class_id = ? AND subject_id = ?", teacher.ID, student.ClassID, subjectID).
		Where("group_id IS NULL OR group_id = ?", student.GroupID)
	if student.ShiftID != 0 {
		q = q.Where("shift_id IS NULL OR shift_id = ?", student.ShiftID)
	}
	var count int64
	q.Count(&count)
	return count > 0
}

func ListMarks(c *gin.Context) {
	var marks []models.Mark
	q := config.DB.Preload("Student").Preload("Subject").Preload("ExamType")
	if studentCode := strings.TrimSpace(c.Query("student_code")); studentCode != "" {
		var student models.Student
		if err := config.DB.Where("student_id = ?", studentCode).First(&student).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				c.JSON(http.StatusNotFound, gin.H{"error": "student not found"})
			} else {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "could not load student"})
			}
			return
		}
		q = q.Where("student_id = ?", student.ID)
	}
	for _, f := range []string{"student_id", "subject_id", "exam_type_id", "year_id"} {
		if v := c.Query(f); v != "" {
			q = q.Where(f+" = ?", v)
		}
	}
	q.Order("id").Find(&marks)
	c.JSON(http.StatusOK, marks)
}

type marksheetRow struct {
	Subject    string  `json:"subject"`
	Marks      float64 `json:"marks"`
	Grade      string  `json:"grade"`
	GradePoint float64 `json:"grade_point"`
}

func Marksheet(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	examTypeID := c.Query("exam_type_id")
	yearID := c.Query("year_id")
	if examTypeID == "" || yearID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "exam_type_id  year_id "})
		return
	}

	var student models.Student
	err := config.DB.Preload("Class").Preload("Year").Preload("Group").Preload("Shift").First(&student, id).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "/  "})
		return
	}

	var exam models.ExamType
	config.DB.First(&exam, examTypeID)

	var marks []models.Mark
	config.DB.Preload("Subject").
		Where("student_id = ? AND exam_type_id = ? AND year_id = ?", id, examTypeID, yearID).
		Order("subject_id").Find(&marks)

	rows := []marksheetRow{}
	total := 0.0
	pointSum := 0.0
	failed := false
	for _, m := range marks {
		g, gp := utils.GradeFromMarks(m.Marks)
		if g == "F" {
			failed = true
		}
		total += m.Marks
		pointSum += gp
		rows = append(rows, marksheetRow{Subject: m.Subject.Name, Marks: m.Marks, Grade: g, GradePoint: gp})
	}

	gpa := 0.0
	result := "No Marks"
	if len(rows) > 0 {
		if failed {
			result = "Failed"
		} else {
			result = "Passed"
			gpa = pointSum / float64(len(rows))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"student":  student,
		"exam":     exam.Name,
		"subjects": rows,
		"total":    total,
		"gpa":      gpa,
		"result":   result,
	})
}
