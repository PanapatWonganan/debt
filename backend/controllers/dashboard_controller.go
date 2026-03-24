package controllers

import (
	"net/http"
	"time"

	"debt-management-backend/config"
	"debt-management-backend/models"
	"github.com/gin-gonic/gin"
)

type DashboardStats struct {
	TotalDebtors       int64   `json:"total_debtors"`
	TotalOutstanding   float64 `json:"total_outstanding"`
	CasesToFollowToday int64   `json:"cases_to_follow_today"`
}

func GetDashboardStats(c *gin.Context) {
	var stats DashboardStats

	// Total debtors
	config.DB.Model(&models.Debtor{}).Count(&stats.TotalDebtors)

	// Total Outstanding Amount
	config.DB.Model(&models.Debtor{}).Select("COALESCE(SUM(outstanding_amount), 0)").Scan(&stats.TotalOutstanding)

	// Cases to follow today
	today := time.Now().Format("2006-01-02")
	config.DB.Model(&models.Debtor{}).Where("DATE(follow_up_date) = ?", today).Count(&stats.CasesToFollowToday)

	c.JSON(http.StatusOK, stats)
}
