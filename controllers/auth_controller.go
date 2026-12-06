package controllers

import (
	"errors"
	"net/http"

	"school-management/config"
	"school-management/models"
	"school-management/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type loginInput struct {
	Email string `json:"email"`
	Identifier string `json:"identifier"`
	Password string `json:"password" binding:"required"`
}

func Login(c *gin.Context) {
	var in loginInput
	if err:= c.ShouldBindJSON(&in); err!= nil || (in.Email == "" && in.Identifier == "") {
 c.JSON(http.StatusBadRequest, gin.H{"error": "email বা student ID এবং password দিন"})
 return
}

	var user models.User
	email:= in.Email
	if email == "" {
 email = in.Identifier
}
	userErr:= config.DB.Where("email = and", email).First(&user).Error
	if userErr == nil {
 if!utils.CheckPassword(user.Password, in.Password) {
 c.JSON(http.StatusUnauthorized, gin.H{"error": "login তথ্য ভুল"})
 return
}
 token, err:= utils.GenerateToken(user.ID, user.Role)
 if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "token তৈরি হয়নি"})
 return
}
 c.JSON(http.StatusOK, gin.H{"token": token, "user": user})
 return
}
	if!errors.Is(userErr, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "login account খুঁজে পাওয়া যায়নি"})
 return
}

	identifier:= in.Identifier
	if identifier == "" {
 identifier = in.Email
}
	var student models.Student
	if err:= config.DB.Where("student_id = and AND status = and", identifier, "active").First(&student).Error; errors.Is(err, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusUnauthorized, gin.H{"error": "login তথ্য ভুল"})
 return
} else if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "student login account খুঁজে পাওয়া যায়নি"})
 return
}
	var credential models.StudentCredential
	if err:= config.DB.Where("student_id = and", student.ID).First(&credential).Error; errors.Is(err, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusUnauthorized, gin.H{"error": "login তথ্য ভুল"})
 return
} else if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "student login account load হয়নি"})
 return
}
	if!utils.CheckPassword(credential.Password, in.Password) {
 c.JSON(http.StatusUnauthorized, gin.H{"error": "login তথ্য ভুল"})
 return
}

	token, err:= utils.GenerateToken(student.ID, "student")
	if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "token তৈরি হয়নি"})
 return
}
	c.JSON(http.StatusOK, gin.H{
 "token": token,
 "user": gin.H{"id": student.ID, "name": student.Name, "role": "student", "student_id": student.StudentID},
})
}

func Profile(c *gin.Context) {
	if c.GetString("role") == "student" {
 var student models.Student
 if err:= config.DB.First(&student, c.GetUint("user_id")).Error; errors.Is(err, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusNotFound, gin.H{"error": "শিক্ষার্থী পাওয়া যায়নি"})
 return
} else if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "শিক্ষার্থীর তথ্য load হয়নি"})
 return
}
 c.JSON(http.StatusOK, gin.H{"id": student.ID, "name": student.Name, "role": "student", "student_id": student.StudentID})
 return
}

	var user models.User
	if err:= config.DB.First(&user, c.GetUint("user_id")).Error; err!= nil {
 c.JSON(http.StatusNotFound, gin.H{"error": "user পাওয়া যায়নি"})
 return
}
	c.JSON(http.StatusOK, user)
}

type changePasswordInput struct {
	OldPassword string `json:"old_password" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8"`
}

func ChangePassword(c *gin.Context) {
	var in changePasswordInput
	if err:= c.ShouldBindJSON(&in); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "নতুন password কমপক্ষে ৮ অক্ষরের হতে হবে"})
 return
}

	if c.GetString("role") == "student" {
 var credential models.StudentCredential
 if err:= config.DB.Where("student_id = and", c.GetUint("user_id")).First(&credential).Error; errors.Is(err, gorm.ErrRecordNotFound) {
 c.JSON(http.StatusNotFound, gin.H{"error": "student login account পাওয়া যায়নি"})
 return
} else if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "student login account load হয়নি"})
 return
}
 if!utils.CheckPassword(credential.Password, in.OldPassword) {
 c.JSON(http.StatusBadRequest, gin.H{"error": "পুরনো password ভুল"})
 return
}
 hash, err:= utils.HashPassword(in.NewPassword)
 if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "password hash হয়নি"})
 return
}
 if err:= config.DB.Model(&credential).Update("password", hash).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "password পরিবর্তন হয়নি"})
 return
}
 c.JSON(http.StatusOK, gin.H{"message": "password পরিবর্তন হয়েছে"})
 return
}

	var user models.User
	if err:= config.DB.First(&user, c.GetUint("user_id")).Error; err!= nil {
 c.JSON(http.StatusNotFound, gin.H{"error": "user পাওয়া যায়নি"})
 return
}
	if!utils.CheckPassword(user.Password, in.OldPassword) {
 c.JSON(http.StatusBadRequest, gin.H{"error": "পুরনো password ভুল"})
 return
}

	hash, err:= utils.HashPassword(in.NewPassword)
	if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "password hash হয়নি"})
 return
}
	if err:= config.DB.Model(&user).Update("password", hash).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "password পরিবর্তন হয়নি"})
 return
}
	c.JSON(http.StatusOK, gin.H{"message": "password পরিবর্তন হয়েছে"})
}

func ListUsers(c *gin.Context) {
	var users []models.User
	config.DB.Order("id").Find(&users)
	c.JSON(http.StatusOK, users)
}

type createUserInput struct {
	Name string `json:"name" binding:"required"`
	Email string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
	Role string `json:"role"`
}

func CreateUser(c *gin.Context) {
	var in createUserInput
	if err:= c.ShouldBindJSON(&in); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "name, email, password (৮+ অক্ষর) দিন"})
 return
}
	if in.Role == "" {
 in.Role = "teacher"
}
	if in.Role!= "admin" && in.Role!= "teacher" && in.Role!= "accountant" {
 c.JSON(http.StatusBadRequest, gin.H{"error": "role হতে হবে admin, teacher বা accountant"})
 return
}

	hash, err:= utils.HashPassword(in.Password)
	if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "password hash হয়নি"})
 return
}

	user:= models.User{Name: in.Name, Email: in.Email, Password: hash, Role: in.Role}
	if err:= config.DB.Create(&user).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "এই email আগে থেকেই আছে"})
 return
}
	c.JSON(http.StatusCreated, user)
}