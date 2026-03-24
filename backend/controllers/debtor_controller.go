package controllers

import (
	"net/http"

	"debt-management-backend/config"
	"debt-management-backend/models"
	"github.com/gin-gonic/gin"
)

func GetDebtors(c *gin.Context) {
	var debtors []models.Debtor
	query := config.DB.Preload("Branch")

	if branchID := c.Query("branch_id"); branchID != "" {
		query = query.Where("branch_id = ?", branchID)
	}
	if status := c.Query("status"); status != "" {
		query = query.Where("status = ?", status)
	}
	if installments := c.Query("outstanding_installments"); installments != "" {
		query = query.Where("outstanding_installments = ?", installments)
	}

	if err := query.Find(&debtors).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch debtors"})
		return
	}
	c.JSON(http.StatusOK, debtors)
}

func CreateDebtor(c *gin.Context) {
	var input models.Debtor

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Create(&input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create debtor"})
		return
	}

	c.JSON(http.StatusCreated, input)
}

func UpdateDebtor(c *gin.Context) {
	id := c.Param("id")
	var debtor models.Debtor
	if err := config.DB.First(&debtor, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Debtor not found"})
		return
	}

	var input models.Debtor
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := config.DB.Model(&debtor).Updates(input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update debtor"})
		return
	}

	c.JSON(http.StatusOK, debtor)
}

func DeleteDebtor(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.Debtor{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete debtor"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Debtor deleted successfully"})
}
