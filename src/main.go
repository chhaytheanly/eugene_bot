package main

import (
	"log"
	"os"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

func loadDotEnv() string {
	err := godotenv.Load()
	if err != nil {
		log.Printf("No .env file found, continuing: %v", err)
	}

	token := os.Getenv("TELEGRAMBOT_TOKEN")
	if token == "" {
		log.Fatal("TELEGRAMBOT_TOKEN not found. Set TELEGRAMBOT_TOKEN in environment or .env")
	}

	return token
}

func sendMessage(bot *tgbotapi.BotAPI, chatID int64, message string) {
	msg := tgbotapi.NewMessage(chatID, message)

	_, err := bot.Send(msg)
	if err != nil {
		log.Printf("Error sending message: %v", err)
	}
}

func parseDuration(input string) time.Duration {
	duration, _ := time.ParseDuration(input)
	if duration == 0 {
		return 0 * time.Second
	}

	return duration
}

func handleReminder(bot *tgbotapi.BotAPI, chatID int64, duration time.Duration, message string) {
	go func() {
		time.Sleep(duration)
		sendMessage(bot, chatID, "⏰ Reminder: "+message)
	}()
}

/*
Runs a task every given duration
*/
func runEvery(duration time.Duration, task func()) {
	go func() {
		ticker := time.NewTicker(duration)
		defer ticker.Stop()

		for {
			task()
			<-ticker.C
		}
	}()
}

/*
Runs a task daily at a specific time
*/
func runDaily(hour int, minute int, task func()) {
	go func() {
		for {
			now := time.Now()
			next := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())

			if next.Before(now) {
				next = next.Add(24 * time.Hour)
			}

			sleepDuration := next.Sub(now)
			time.Sleep(sleepDuration)

			task()
		}
	}()
}

func main() {

	token := loadDotEnv()

	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Bot started as @%s", bot.Self.UserName)

	updateConfig := tgbotapi.NewUpdate(0)
	updateConfig.Timeout = 60

	updates := bot.GetUpdatesChan(updateConfig)

	var chatID int64

	/*
		Water reminder every hour
	*/
	runEvery(1*time.Hour, func() {
		if chatID != 0 {
			sendMessage(bot, chatID, "💧 Drink water!")
		}
	})

	/*
		11:30 AM reminder
	*/
	runDaily(11, 30, func() {
		if chatID != 0 {
			sendMessage(bot, chatID, "❤️ It's time to take your girlfriend from workplace")
		}
	})

	/*
		5:30 PM reminder
	*/
	runDaily(17, 30, func() {
		if chatID != 0 {
			sendMessage(bot, chatID, "🍚 It's 5:30 PM — Eat rice!")
		}
	})

	for update := range updates {

		if update.Message == nil {
			continue
		}

		chatID = update.Message.Chat.ID
		text := update.Message.Text

		if strings.HasPrefix(text, "/start") {
			sendMessage(bot, chatID, "🤖 Reminder bot activated!")
			continue
		}

		if strings.HasPrefix(text, "/remind") {

			parts := strings.SplitN(text, " ", 3)

			if len(parts) < 3 {
				sendMessage(bot, chatID, "Usage: /remind 10s message")
				continue
			}

			duration := parseDuration(parts[1])
			message := parts[2]

			handleReminder(bot, chatID, duration, message)

			sendMessage(bot, chatID, "✅ Reminder set!")
		}
	}
}
