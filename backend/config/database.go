package config

import (
	"log"

	"debt-management-backend/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("debt_management.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate models
	err = database.AutoMigrate(&models.Branch{}, &models.Debtor{}, &models.User{}, &models.Notice{})
	if err != nil {
		log.Fatal("Failed to auto migrate database:", err)
	}

	log.Println("Database connection established & models migrated.")
	DB = database
}
