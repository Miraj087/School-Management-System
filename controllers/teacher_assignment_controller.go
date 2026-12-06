package controllers

import (
	"net/http"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
)

type teacherAssignmentInput struct {
	TeacherID uint  `json:"teacher_id" binding:"required"`
	ClassID   uint  `json:"class_id" binding:"required"`
	SubjectID uint  `json:"subject_id" binding:"required"`
	GroupID   *uint `json:"group_id"`
	ShiftID   *uint `json:"shift_id"`
}

func ListTeacherAssignments(c *gin.Context) {
	var assignments []models.TeacherAssignment
	q := config.DB.Preload("Class").Preload("Subject").Preload("Group").Preload("Shift")
	if teacherID := c.Query("teacher_id"); teacherID != "" {
		q = q.Where("teacher_id = ?", teacherID)
	}
	if classID := c.Query("class_id"); classID != "" {
		q = q.Where("class_id = ?", classID)
	}
	q.Order("id").Find(&assignments)
	c.JSON(http.StatusOK, assignments)
}

func CreateTeacherAssignment(c *gin.Context) {
	var in teacherAssignmentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "teacher_id, class_id  subject_id "})
		return
	}
	assignment := models.TeacherAssignment{
		TeacherID: in.TeacherID, ClassID: in.ClassID, SubjectID: in.SubjectID,
		GroupID: in.GroupID, ShiftID: in.ShiftID,
	}
	if err := config.DB.Create(&assignment).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": " assignment       "})
		return
	}
	config.DB.Preload("Class").Preload("Subject").Preload("Group").Preload("Shift").
		First(&assignment, assignment.ID)
	c.JSON(http.StatusCreated, assignment)
}

func DeleteTeacherAssignment(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	config.DB.Delete(&models.TeacherAssignment{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "assignment   "})
}
