package controllers

import (
	"net/http"

	"debt-management-backend/config"
	"debt-management-backend/models"
	"github.com/gin-gonic/gin"
)

func GetBranches(c *gin.Context) {
	var branches []models.Branch
	if err := config.DB.Find(&branches).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch branches"})
		return
	}
	c.JSON(http.StatusOK, branches)
}

func CreateBranch(c *gin.Context) {
	var input struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	branch := models.Branch{Name: input.Name}
	if err := config.DB.Create(&branch).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create branch"})
		return
	}

	c.JSON(http.StatusCreated, branch)
}

func DeleteBranch(c *gin.Context) {
	id := c.Param("id")
	var branch models.Branch
	
	if err := config.DB.First(&branch, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Branch not found"})
		return
	}

	// Optional: Check if the branch has associated Debtors before deleting to prevent orphaned records or use cascade.
	// We will simply allow soft delete as gorm handles DeletedAt automatically.
	if err := config.DB.Delete(&branch).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete branch"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Branch deleted successfully"})
}
