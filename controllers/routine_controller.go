package controllers

import (
	"net/http"
	"strings"
	"time"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
)

type routineInput struct {
	ClassID uint `json:"class_id" binding:"required"`
	Day string `json:"day" binding:"required"`
	StartTime string `json:"start_time" binding:"required"`
	EndTime string `json:"end_time" binding:"required"`
	SubjectID uint `json:"subject_id" binding:"required"`
	TeacherID uint `json:"teacher_id" binding:"required"`
}

var weekdays = map[string]bool{
	"monday": true, "tuesday": true, "wednesday": true,
	"thursday": true, "friday": true, "saturday": true, "sunday": true,
}

func validRoutineInput(in routineInput) bool {
	start, startErr:= time.Parse("15:04", in.StartTime)
	end, endErr:= time.Parse("15:04", in.EndTime)
	return weekdays[strings.ToLower(in.Day)] &&
 startErr == nil && endErr == nil && start.Before(end) &&
 in.ClassID > 0 && in.SubjectID > 0 && in.TeacherID > 0
}

func ListRoutines(c *gin.Context) {
	var routines []models.ClassRoutine
	q:= config.DB.Preload("Class").Preload("Subject").Preload("Teacher").Preload("Teacher.User")
	if classID:= c.Query("class_id"); classID!= "" {
 q = q.Where("class_id = and", classID)
}
	if day:= c.Query("day"); day!= "" {
 q = q.Where("lower(day) = and", strings.ToLower(day))
}
	if teacherID:= c.Query("teacher_id"); teacherID!= "" {
 q = q.Where("teacher_id = and", teacherID)
}
	if err:= q.Order("day, start_time").Find(&routines).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "routine load হয়নি"})
 return
}
	c.JSON(http.StatusOK, routines)
}

func CreateRoutine(c *gin.Context) {
	var in routineInput
	if err:= c.ShouldBindJSON(&in); err!= nil ||!validRoutineInput(in) {
 c.JSON(http.StatusBadRequest, gin.H{"error": "সঠিক class, subject, teacher, weekday এবং HH:MM সময় দিন"})
 return
}
	routine:= models.ClassRoutine{
 ClassID: in.ClassID, Day: strings.ToLower(in.Day), StartTime: in.StartTime,
 EndTime: in.EndTime, SubjectID: in.SubjectID, TeacherID: in.TeacherID,
}
	conflict, err:= routineHasConflict(routine, 0)
	if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "routine যাচাই করা যায়নি"})
 return
}
	if conflict {
 c.JSON(http.StatusConflict, gin.H{"error": "এই সময়ে class-এর অন্য routine আছে"})
 return
}
	if err:= config.DB.Create(&routine).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "routine save হয়নি; একই সময়ের class routine বা ID যাচাই করুন"})
 return
}
	if err:= config.DB.Preload("Class").Preload("Subject").Preload("Teacher").Preload("Teacher.User").
 First(&routine, routine.ID).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "routine save হয়েছে কিন্তু details load হয়নি"})
 return
}
	c.JSON(http.StatusCreated, routine)
}

func UpdateRoutine(c *gin.Context) {
	id, ok:= parseID(c)
	if!ok {
 return
}
	var in routineInput
	if err:= c.ShouldBindJSON(&in); err!= nil ||!validRoutineInput(in) {
 c.JSON(http.StatusBadRequest, gin.H{"error": "সঠিক class, subject, teacher, weekday এবং HH:MM সময় দিন"})
 return
}
	var routine models.ClassRoutine
	if err:= config.DB.First(&routine, id).Error; err!= nil {
 c.JSON(http.StatusNotFound, gin.H{"error": "routine পাওয়া যায়নি"})
 return
}
	routine.ClassID = in.ClassID
	routine.Day = strings.ToLower(in.Day)
	routine.StartTime = in.StartTime
	routine.EndTime = in.EndTime
	routine.SubjectID = in.SubjectID
	routine.TeacherID = in.TeacherID
	conflict, err:= routineHasConflict(routine, routine.ID)
	if err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "routine যাচাই করা যায়নি"})
 return
}
	if conflict {
 c.JSON(http.StatusConflict, gin.H{"error": "এই সময়ে class-এর অন্য routine আছে"})
 return
}
	if err:= config.DB.Save(&routine).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "routine update হয়নি; একই সময়ের class routine বা ID যাচাই করুন"})
 return
}
	if err:= config.DB.Preload("Class").Preload("Subject").Preload("Teacher").Preload("Teacher.User").
 First(&routine, routine.ID).Error; err!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "routine update হয়েছে কিন্তু details load হয়নি"})
 return
}
	c.JSON(http.StatusOK, routine)
}

func DeleteRoutine(c *gin.Context) {
	id, ok:= parseID(c)
	if!ok {
 return
}
	result:= config.DB.Delete(&models.ClassRoutine{}, id)
	if result.Error!= nil {
 c.JSON(http.StatusInternalServerError, gin.H{"error": "routine delete হয়নি"})
 return
}
	if result.RowsAffected == 0 {
 c.JSON(http.StatusNotFound, gin.H{"error": "routine পাওয়া যায়নি"})
 return
}
	c.JSON(http.StatusOK, gin.H{"message": "routine মুছে ফেলা হয়েছে"})
}

func routineHasConflict(routine models.ClassRoutine, excludeID uint) (bool, error) {
	q:= config.DB.Model(&models.ClassRoutine{}).
 Where("(class_id = and OR teacher_id = and) AND lower(day) = and AND start_time < and AND end_time > and",
 routine.ClassID, routine.TeacherID, strings.ToLower(routine.Day), routine.EndTime, routine.StartTime)
	if excludeID > 0 {
 q = q.Where("id <> and", excludeID)
}
	var count int64
	if err:= q.Count(&count).Error; err!= nil {
 return false, err
}
	return count > 0, nil
}