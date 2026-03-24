package services

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"debt-management-backend/config"
	"debt-management-backend/models"
	"github.com/robfig/cron/v3"
)

func InitCronJobs() {
	c := cron.New()

	// Every day at 08:00 AM
	_, err := c.AddFunc("0 8 * * *", func() {
		SendDailySummary()
	})

	if err != nil {
		log.Fatalf("Error adding cron job: %v", err)
	}

	c.Start()
	log.Println("Cron jobs started.")
}

func SendDailySummary() {
	today := time.Now().Format("2006-01-02")
	var count int64

	// Count today's cases
	config.DB.Model(&models.Debtor{}).Where("DATE(follow_up_date) = ?", today).Count(&count)

	if count > 0 {
		var debtors []models.Debtor
		config.DB.Preload("Branch").Where("DATE(follow_up_date) = ?", today).Find(&debtors)

		// Group by branch
		branchCounts := make(map[string]int)
		for _, d := range debtors {
			branchCounts[d.Branch.Name]++
		}

		message := fmt.Sprintf("🗓 สรุปงานติดตามหนี้ประจำวันที่ %s\n\n📌 วันนี้มีลูกค้าที่ต้องติดตาม จำนวน %d ราย\n\nแจกแจงตามสาขาดังนี้:\n", today, count)
		for branch, c := range branchCounts {
			message += fmt.Sprintf("- %s: %d ราย\n", branch, c)
		}
		message += "\nกดยืนยันหรือดูรายละเอียดได้ในระบบ Dashboard ครับ"

		chatIDStr := os.Getenv("TELEGRAM_CHAT_ID")
		if chatIDStr != "" && chatIDStr != "your_chat_id" {
			chatID, _ := strconv.ParseInt(chatIDStr, 10, 64)
			err := SendMessage(chatID, message)
			if err != nil {
				log.Printf("Failed to send telegram message: %v", err)
			} else {
				log.Println("Sent daily telegram summary successfully.")
			}
		} else {
			log.Println("TELEGRAM_CHAT_ID not set. Daily summary generated but not sent:")
			log.Println(message)
		}
	} else {
		log.Println("No debtors to follow up today.")
	}
}
