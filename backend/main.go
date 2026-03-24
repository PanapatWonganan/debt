package main

import (
	"log"
	"os"

	"debt-management-backend/config"
	"debt-management-backend/models"
	"debt-management-backend/routes"
	"debt-management-backend/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

func seedAdmin() {
	var count int64
	config.DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		hash, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
		admin := models.User{
			Username:     "admin",
			PasswordHash: string(hash),
			Role:         "admin",
		}
		config.DB.Create(&admin)
		log.Println("Seeded default admin user (admin / admin123)")
	}
}

func main() {
	// Load .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found")
	}

	// Connect to Database
	config.ConnectDatabase()

	// Seed Admin User
	seedAdmin()

	// Initialize Telegram Bot
	services.InitTelegramBot()

	// Initialize Cron Jobs
	services.InitCronJobs()

	// Initialize Gin app
	app := gin.Default()

	// CORS Setup
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowAllOrigins = true
	corsConfig.AllowHeaders = []string{"Origin", "Content-Length", "Content-Type", "Authorization"}
	app.Use(cors.New(corsConfig))

	// Setup API Routes
	routes.SetupRoutes(app)

	app.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s", port)
	app.Run(":" + port)
}
