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
	"gorm.io/gorm/clause"
)

type studentInput struct {
	models.Student
	Password string `json:"password"`
}

func ListStudents(c *gin.Context) {
	var students []models.Student
	q:= config.DB.Preload("Class").Preload("Year").Preload("Group").Preload("Shift")

	if v:= c.Query("class_id"); v!= "" {
 q = q.Where("class_id = and", v)
}
	if v:= c.Query("year_id"); v!= "" {
 q = q.Where("year_id = and", v)
}
	if v:= c.Query("group_id"); v!= "" {
 q = q.Where("group_id = and", v)
}
	if v:= c.Query("shift_id"); v!= "" {
 q = q.Where("shift_id = and", v)
}
	if v:= c.Query("search"); v!= "" {
 q = q.Where("name LIKE and", "%"+v+"%")
}
	if v:= c.Query("status"); v!= "" {
 q = q.Where("status = and", v)
}

	q.Order("class_id, roll, id").Find(&students)
	c.JSON(http.StatusOK, students)
}

func GetStudent(c *gin.Context) {
	id, ok:= parseID(c)
	if!ok {
 return
}
	var s models.Student
	err:= config.DB.Preload("Class").Preload("Year").Preload("Group").Preload("Shift").First(&s, id).Error
	if err!= nil {
 c.JSON(http.StatusNotFound, gin.H{"error": "ছাত্র/ছাত্রী পাওয়া যায়নি"})
 return
}
	c.JSON(http.StatusOK, s)
}

func CreateStudent(c *gin.Context) {
	var in studentInput
	if err:= c.ShouldBindJSON(&in); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "name, class_id, year_id, shift_id দিতে হবে"})
 return
}
	s:= in.Student
	s.ID = 0
	if s.Status == "" {
 s.Status = "active"
}
	hash, err:= hashStudentPassword(in.Password, s.StudentID)
	if err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
 return
}
	if err:= config.DB.Transaction(func(tx *gorm.DB) error {
 if err:= tx.Omit(clause.Associations).Create(&s).Error; err!= nil {
 return err
}
 if hash!= "" {
 return tx.Create(&models.StudentCredential{StudentID: s.ID, Password: hash}).Error
}
 return nil
}); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "শিক্ষার্থী বা login account save হয়নি; Student ID unique কিনা যাচাই করুন"})
 return
}
	config.DB.Preload("Class").Preload("Year").Preload("Group").Preload("Shift").First(&s, s.ID)
	c.JSON(http.StatusCreated, s)
}

func UpdateStudent(c *gin.Context) {
	id, ok:= parseID(c)
	if!ok {
 return
}
	var existing models.Student
	if err:= config.DB.First(&existing, id).Error; err!= nil {
 c.JSON(http.StatusNotFound, gin.H{"error": "ছাত্র/ছাত্রী পাওয়া যায়নি"})
 return
}

	var in studentInput
	if err:= c.ShouldBindJSON(&in); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "name, class_id, year_id, shift_id দিতে হবে"})
 return
}
	s:= in.Student
	s.ID = existing.ID
	s.CreatedAt = existing.CreatedAt
	hash, err:= hashStudentPassword(in.Password, s.StudentID)
	if err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
 return
}
	if err:= config.DB.Transaction(func(tx *gorm.DB) error {
 if err:= tx.Omit(clause.Associations).Save(&s).Error; err!= nil {
 return err
}
 if hash == "" {
 return nil
}
 var credential models.StudentCredential
 result:= tx.Where("student_id = and", s.ID).First(&credential)
 if result.Error == gorm.ErrRecordNotFound {
 credential = models.StudentCredential{StudentID: s.ID}
} else if result.Error!= nil {
 return result.Error
}
 credential.Password = hash
 return tx.Save(&credential).Error
}); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "শিক্ষার্থী বা login password update হয়নি"})
 return
}
	config.DB.Preload("Class").Preload("Year").Preload("Group").Preload("Shift").First(&s, s.ID)
	c.JSON(http.StatusOK, s)
}

func DeleteStudent(c *gin.Context) {
	id, ok:= parseID(c)
	if!ok {
 return
}
	if err:= config.DB.Transaction(func(tx *gorm.DB) error {
 if err:= tx.Delete(&models.StudentCredential{}, "student_id = and", id).Error; err!= nil {
 return err
}
 if err:= tx.Where("student_id = and", id).Delete(&models.StudentFee{}).Error; err!= nil {
 return err
}
 if err:= tx.Where("student_id = and", id).Delete(&models.Attendance{}).Error; err!= nil {
 return err
}
 if err:= tx.Where("student_id = and", id).Delete(&models.Mark{}).Error; err!= nil {
 return err
}
 return tx.Delete(&models.Student{}, id).Error
}); err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "শিক্ষার্থীর তথ্য মুছে ফেলা যায়নি"})
 return
}
	c.JSON(http.StatusOK, gin.H{"message": "মুছে ফেলা হয়েছে"})
}

func hashStudentPassword(password, studentID string) (string, error) {
	if password == "" {
 return "", nil
}
	if strings.TrimSpace(studentID) == "" {
 return "", errors.New("login account-এর জন্য Student ID দিতে হবে")
}
	if len(password) < 8 {
 return "", errors.New("student login password কমপক্ষে ৮ অক্ষরের হতে হবে")
}
	return utils.HashPassword(password)
}