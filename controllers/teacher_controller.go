package controllers

import (
	"net/http"

	"school-management/config"
	"school-management/models"
	"school-management/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type createTeacherInput struct {
	Name          string `json:"name" binding:"required"`
	Email         string `json:"email" binding:"required,email"`
	Password      string `json:"password" binding:"required,min=8"`
	EmployeeID    string `json:"employee_id"`
	Phone         string `json:"phone"`
	Address       string `json:"address"`
	Qualification string `json:"qualification"`
	Department    string `json:"department"`
	Designation   string `json:"designation"`
	JoiningDate   string `json:"joining_date"`
	Status        string `json:"status"`
	Bio           string `json:"bio"`
}

func ListTeachers(c *gin.Context) {
	var teachers []models.Teacher
	config.DB.Preload("User").
		Preload("Assignments").
		Preload("Assignments.Class").
		Preload("Assignments.Subject").
		Order("id").
		Find(&teachers)
	c.JSON(http.StatusOK, teachers)
}

func CreateTeacher(c *gin.Context) {
	var in createTeacherInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name, email     password "})
		return
	}

	hash, err := utils.HashPassword(in.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "password hash "})
		return
	}
	if in.Status == "" {
		in.Status = "active"
	}

	var teacher models.Teacher
	err = config.DB.Transaction(func(tx *gorm.DB) error {
		user := models.User{Name: in.Name, Email: in.Email, Password: hash, Role: "teacher"}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		teacher = models.Teacher{
			UserID: user.ID, EmployeeID: in.EmployeeID, Phone: in.Phone,
			Address: in.Address, Qualification: in.Qualification, Department: in.Department,
			Designation: in.Designation, JoiningDate: in.JoiningDate, Status: in.Status, Bio: in.Bio,
		}
		return tx.Create(&teacher).Error
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": " email     teacher   "})
		return
	}
	config.DB.Preload("User").Preload("Assignments").First(&teacher, teacher.ID)
	c.JSON(http.StatusCreated, teacher)
}

func UpdateTeacher(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var teacher models.Teacher
	if err := config.DB.Preload("User").First(&teacher, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "teacher  "})
		return
	}

	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "  "})
		return
	}

	userFields := map[string]bool{"name": true, "email": true}
	userInput := map[string]interface{}{}
	teacherInput := map[string]interface{}{}
	for key, value := range input {
		if userFields[key] {
			userInput[key] = value
		} else if key != "id" && key != "user_id" && key != "assignments" {
			teacherInput[key] = value
		}
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if len(teacherInput) > 0 {
			if err := tx.Model(&teacher).Updates(teacherInput).Error; err != nil {
				return err
			}
		}
		if len(userInput) > 0 {
			if err := tx.Model(&teacher.User).Updates(userInput).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "teacher update "})
		return
	}
	config.DB.Preload("User").Preload("Assignments").First(&teacher, id)
	c.JSON(http.StatusOK, teacher)
}

func DeleteTeacher(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var teacher models.Teacher
	if err := config.DB.First(&teacher, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "teacher  "})
		return
	}
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("teacher_id = ?", teacher.ID).Delete(&models.TeacherAssignment{}).Error; err != nil {
			return err
		}
		if err := tx.Where("teacher_id = ?", teacher.ID).Delete(&models.ClassRoutine{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&teacher).Error; err != nil {
			return err
		}
		return tx.Delete(&models.User{}, teacher.UserID).Error
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "teacher delete "})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "teacher   "})
}
