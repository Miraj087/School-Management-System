package controllers

import (
	"net/http"

	"school-management/config"
	"school-management/models"

	"github.com/gin-gonic/gin"
)

type feeInput struct {
	StudentID  uint     `json:"student_id"`
	Title      string   `json:"title"`
	Period     string   `json:"period"`
	Amount     *float64 `json:"amount"`
	PaidAmount *float64 `json:"paid_amount"`
}

type feeResponse struct {
	ID         uint           `json:"id"`
	StudentID  uint           `json:"student_id"`
	Title      string         `json:"title"`
	Period     string         `json:"period"`
	Amount     float64        `json:"amount"`
	PaidAmount float64        `json:"paid_amount"`
	DueAmount  float64        `json:"due_amount"`
	Status     string         `json:"status"`
	Student    models.Student `json:"student"`
}

func toFeeResponse(fee models.StudentFee) feeResponse {
	status := "unpaid"
	if fee.PaidAmount >= fee.Amount {
		status = "paid"
	} else if fee.PaidAmount > 0 {
		status = "partial"
	}
	return feeResponse{
		ID: fee.ID, StudentID: fee.StudentID, Title: fee.Title, Period: fee.Period,
		Amount: fee.Amount, PaidAmount: fee.PaidAmount, DueAmount: fee.Amount - fee.PaidAmount,
		Status: status, Student: fee.Student,
	}
}

func validFeeInput(in feeInput, requireStudent bool) bool {
	return (!requireStudent || in.StudentID > 0) &&
		in.Title != "" && in.Period != "" && in.Amount != nil && *in.Amount > 0 &&
		(in.PaidAmount == nil || (*in.PaidAmount >= 0 && *in.PaidAmount <= *in.Amount))
}

func ListFees(c *gin.Context) {
	var fees []models.StudentFee
	q := config.DB.Preload("Student")
	if studentID := c.Query("student_id"); studentID != "" {
		q = q.Where("student_id = ?", studentID)
	}
	if period := c.Query("period"); period != "" {
		q = q.Where("period = ?", period)
	}
	switch c.Query("status") {
	case "unpaid":
		q = q.Where("paid_amount = 0")
	case "partial":
		q = q.Where("paid_amount > 0 AND paid_amount < amount")
	case "paid":
		q = q.Where("paid_amount >= amount")
	}
	if err := q.Order("period DESC, id").Find(&fees).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fees load "})
		return
	}
	result := make([]feeResponse, 0, len(fees))
	for _, fee := range fees {
		result = append(result, toFeeResponse(fee))
	}
	c.JSON(http.StatusOK, result)
}

func CreateFee(c *gin.Context) {
	var in feeInput
	if err := c.ShouldBindJSON(&in); err != nil || !validFeeInput(in, true) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "student_id, title, period, positive amount  valid paid_amount "})
		return
	}
	fee := models.StudentFee{
		StudentID: in.StudentID, Title: in.Title, Period: in.Period,
		Amount: *in.Amount,
	}
	if in.PaidAmount != nil {
		fee.PaidAmount = *in.PaidAmount
	}
	if err := config.DB.Create(&fee).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fee save ; student   period- fee  "})
		return
	}
	if err := config.DB.Preload("Student").First(&fee, fee.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fee save   details load "})
		return
	}
	c.JSON(http.StatusCreated, toFeeResponse(fee))
}

func UpdateFee(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var fee models.StudentFee
	if err := config.DB.First(&fee, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "fee  "})
		return
	}
	var in feeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fee   "})
		return
	}
	if in.Title != "" {
		fee.Title = in.Title
	}
	if in.Period != "" {
		fee.Period = in.Period
	}
	if in.Amount != nil {
		if *in.Amount <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "amount    "})
			return
		}
		fee.Amount = *in.Amount
	}
	paidAmount := fee.PaidAmount
	if in.PaidAmount != nil {
		paidAmount = *in.PaidAmount
	}
	if paidAmount < 0 || paidAmount > fee.Amount {
		c.JSON(http.StatusBadRequest, gin.H{"error": "paid_amount   amount-   "})
		return
	}
	fee.PaidAmount = paidAmount
	if err := config.DB.Save(&fee).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "fee update "})
		return
	}
	if err := config.DB.Preload("Student").First(&fee, fee.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fee update   details load "})
		return
	}
	c.JSON(http.StatusOK, toFeeResponse(fee))
}

func DeleteFee(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	result := config.DB.Delete(&models.StudentFee{}, id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "fee delete "})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "fee  "})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "fee   "})
}
