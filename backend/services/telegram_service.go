package services

import (
	"log"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var Bot *tgbotapi.BotAPI

func InitTelegramBot() {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" || token == "your_token_here" {
		log.Println("WARNING: Telegram bot token not set. Bot will not start.")
		return
	}

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatalf("Failed to connect to Telegram bot: %v", err)
	}

	Bot = bot
	log.Printf("Authorized on Telegram account %s", bot.Self.UserName)
}

func SendMessage(chatID int64, text string) error {
	if Bot == nil {
		return nil // Bot not enabled
	}
	msg := tgbotapi.NewMessage(chatID, text)
	_, err := Bot.Send(msg)
	return err
}
