package controllers

import (
	"errors"
	"net/http"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func StudentProfile(c *gin.Context) {
	var student models.Student
	err:= config.DB.Preload("Class").Preload("Year").Preload("Group").Preload("Shift").
 First(&student, c.GetUint("user_id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusNotFound, gin.H{"error": "শিক্ষার্থী পাওয়া যায়নি"})
 return
} else if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "শিক্ষার্থীর তথ্য load হয়নি"})
 return
}
	c.JSON(http.StatusOK, student)
}

func StudentMarks(c *gin.Context) {
	var marks []models.Mark
	if err:= config.DB.Preload("Subject").Preload("ExamType").
 Where("student_id = and", c.GetUint("user_id")).Order("year_id DESC, exam_type_id, subject_id").
 Find(&marks).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "নম্বর load হয়নি"})
 return
}
	c.JSON(http.StatusOK, marks)
}

func StudentAttendance(c *gin.Context) {
	var attendance []models.Attendance
	if err:= config.DB.Preload("Class").
 Where("student_id = and", c.GetUint("user_id")).Order("date DESC, id").
 Find(&attendance).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "উপস্থিতির তথ্য load হয়নি"})
 return
}
	c.JSON(http.StatusOK, attendance)
}

func StudentFees(c *gin.Context) {
	var fees []models.StudentFee
	if err:= config.DB.Preload("Student").
 Where("student_id = and", c.GetUint("user_id")).Order("period DESC, id").
 Find(&fees).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "fee তথ্য load হয়নি"})
 return
}
	result:= make([]feeResponse, 0, len(fees))
	for _, fee:= range fees {
 result = append(result, toFeeResponse(fee))
}
	c.JSON(http.StatusOK, result)
}

func StudentRoutines(c *gin.Context) {
	var student models.Student
	if err:= config.DB.First(&student, c.GetUint("user_id")).Error; errors.Is(err, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusNotFound, gin.H{"error": "শিক্ষার্থী পাওয়া যায়নি"})
 return
} else if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "শিক্ষার্থীর তথ্য load হয়নি"})
 return
}
	var routines []models.ClassRoutine
	if err:= config.DB.Preload("Class").Preload("Subject").Preload("Teacher").Preload("Teacher.User").
 Where("class_id = and", student.ClassID).Order("day, start_time").Find(&routines).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "রুটিন load হয়নি"})
 return
}
	c.JSON(http.StatusOK, routines)
}