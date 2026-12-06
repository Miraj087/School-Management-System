package controllers

import (
	"net/http"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
)

func MyTeacherProfile(c *gin.Context) {
	var teacher models.Teacher
	err := config.DB.Where("user_id = ?", c.GetUint("user_id")).
		Preload("User").
		Preload("Assignments").
		Preload("Assignments.Class").
		Preload("Assignments.Subject").
		Preload("Assignments.Group").
		Preload("Assignments.Shift").
		First(&teacher).Error
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "teacher profile  "})
		return
	}
	c.JSON(http.StatusOK, teacher)
}

func UpdateMyTeacherProfile(c *gin.Context) {
	var teacher models.Teacher
	if err := config.DB.Where("user_id = ?", c.GetUint("user_id")).First(&teacher).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "teacher profile  "})
		return
	}

	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "  "})
		return
	}
	for key := range input {
		if key == "id" || key == "user_id" || key == "status" || key == "employee_id" || key == "department" || key == "designation" {
			delete(input, key)
		}
	}
	if len(input) > 0 {
		if err := config.DB.Model(&teacher).Updates(input).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "profile update "})
			return
		}
	}
	config.DB.Preload("User").Preload("Assignments").First(&teacher, teacher.ID)
	c.JSON(http.StatusOK, teacher)
}
