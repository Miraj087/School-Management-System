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
