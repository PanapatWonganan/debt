package routes

import (
	"debt-management-backend/controllers"
	"debt-management-backend/middlewares"
	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// Public routes
	api.POST("/login", controllers.Login)

	// Protected routes
	protected := api.Group("/")
	protected.Use(middlewares.JWTAuthMiddleware())
	{
		// Branch routes
		protected.GET("/branches", controllers.GetBranches)
		protected.POST("/branches", controllers.CreateBranch)
		protected.DELETE("/branches/:id", controllers.DeleteBranch)

		// Debtor routes
		protected.GET("/debtors", controllers.GetDebtors)
		protected.POST("/debtors", controllers.CreateDebtor)
		protected.PUT("/debtors/:id", controllers.UpdateDebtor)
		protected.DELETE("/debtors/:id", controllers.DeleteDebtor)

		// Notice routes
		protected.GET("/debtors/:id/notices", controllers.GetNoticesByDebtor)
		protected.POST("/debtors/:id/notices", controllers.CreateNotice)

		// Dashboard route
		protected.GET("/dashboard/stats", controllers.GetDashboardStats)
	}
}
