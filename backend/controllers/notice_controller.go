package controllers

import (
	"net/http"
	"time"

	"debt-management-backend/config"
	"debt-management-backend/models"

	"github.com/gin-gonic/gin"
)

type CreateNoticeRequest struct {
	Status           string     `json:"status" binding:"required"`
	Note             string     `json:"note"`
	NextFollowUpDate *time.Time `json:"next_follow_up_date"`
}

func GetNoticesByDebtor(c *gin.Context) {
	debtorID := c.Param("id")
	var notices []models.Notice

	if err := config.DB.Where("debtor_id = ?", debtorID).Preload("User").Order("created_at desc").Find(&notices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch notices"})
		return
	}

	c.JSON(http.StatusOK, notices)
}

func CreateNotice(c *gin.Context) {
	debtorID := c.Param("id")
	userID, _ := c.Get("userID")

	var req CreateNoticeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	var debtor models.Debtor
	if err := config.DB.First(&debtor, debtorID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Debtor not found"})
		return
	}

	// Handle the JWT claims which might parse numbers as float64
	var parsedUserID uint
	switch v := userID.(type) {
	case float64:
		parsedUserID = uint(v)
	case uint:
		parsedUserID = v
	case int:
		parsedUserID = uint(v)
	}

	notice := models.Notice{
		DebtorID:         debtor.ID,
		UserID:           parsedUserID,
		Status:           req.Status,
		Note:             req.Note,
		NextFollowUpDate: req.NextFollowUpDate,
		CreatedAt:        time.Now(),
	}

	if err := config.DB.Create(&notice).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create notice"})
		return
	}

	// Update Debtors status and follow up date based on the notice
	if req.NextFollowUpDate != nil {
		debtor.FollowUpDate = *req.NextFollowUpDate
	}
	debtor.Status = req.Status
	config.DB.Save(&debtor)

	config.DB.Preload("User").First(&notice, notice.ID)

	c.JSON(http.StatusCreated, notice)
}
