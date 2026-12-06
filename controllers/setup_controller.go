package controllers

import (
	"net/http"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
)


func ListItems[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
 var items []T
 config.DB.Order("id").Find(&items)
 c.JSON(http.StatusOK, items)
}
}

func CreateItem[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
 var item T
 if err:= c.ShouldBindJSON(&item); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "তথ্য সঠিক নয়"})
 return
}
 if err:= config.DB.Create(&item).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "নামটি আগে থেকেই আছে বা তথ্য ভুল"})
 return
}
 c.JSON(http.StatusCreated, item)
}
}

func UpdateItem[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
 id, ok:= parseID(c)
 if!ok {
 return
}

 var item T
 if err:= config.DB.First(&item, id).Error; err!= nil {
 c.JSON(http.StatusNotFound, gin.H{"error": "পাওয়া যায়নি"})
 return
}

 var input map[string]interface{}
 if err:= c.ShouldBindJSON(&input); err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "তথ্য সঠিক নয়"})
 return
}
 delete(input, "id")

 if err:= config.DB.Model(&item).Updates(input).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "update হয়নি (নাম হয়তো আগে থেকেই আছে)"})
 return
}
 config.DB.First(&item, id)
 c.JSON(http.StatusOK, item)
}
}

func DeleteItem[T any]() gin.HandlerFunc {
	return func(c *gin.Context) {
 id, ok:= parseID(c)
 if!ok {
 return
}
 var item T
 if err:= config.DB.Delete(&item, id).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "delete হয়নি"})
 return
}
 c.JSON(http.StatusOK, gin.H{"message": "মুছে ফেলা হয়েছে"})
}
}


func ListAssignSubjects(c *gin.Context) {
	var items []models.AssignSubject
	q:= config.DB.Preload("Class").Preload("Subject")
	if classID:= c.Query("class_id"); classID!= "" {
 q = q.Where("class_id = and", classID)
}
	q.Order("id").Find(&items)
	c.JSON(http.StatusOK, items)
}

func CreateAssignSubject(c *gin.Context) {
	var in models.AssignSubject
	if err:= c.ShouldBindJSON(&in); err!= nil || in.ClassID == 0 || in.SubjectID == 0 {
 c.JSON(http.StatusBadRequest, gin.H{"error": "class_id ও subject_id দিন"})
 return
}
	if in.FullMark == 0 {
 in.FullMark = 100
}
	if in.PassMark == 0 {
 in.PassMark = 33
}
	in.ID = 0
	if err:= config.DB.Create(&in).Error; err!= nil {
 c.JSON(http.StatusBadRequest, gin.H{"error": "এই class এ subject আগে থেকেই আছে"})
 return
}
	config.DB.Preload("Class").Preload("Subject").First(&in, in.ID)
	c.JSON(http.StatusCreated, in)
}

func DeleteAssignSubject(c *gin.Context) {
	id, ok:= parseID(c)
	if!ok {
 return
}
	config.DB.Delete(&models.AssignSubject{}, id)
	c.JSON(http.StatusOK, gin.H{"message": "মুছে ফেলা হয়েছে"})
}