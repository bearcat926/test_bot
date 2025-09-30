package main

import (
	"Gobot-vio/tgbot"
	"log"
	"net/http"
	"os"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// 定义环境变量
var (
	BOT_TOKEN      = os.Getenv("BOT_TOKEN")
	TG_WEBHOOK_URL = os.Getenv("TG_WEBHOOK_URL")
	port           = os.Getenv("PORT")
)

func main() {
	// 初始化bot
	bot, err := tgbotapi.NewBotAPI(BOT_TOKEN)
	if err != nil {
		log.Fatal(err)
	}
	bot.Debug = true
	log.Printf("Authorized on account %s", bot.Self.UserName)

	// 检查是否已经设置过 Webhook
	_, err = bot.GetWebhookInfo()
	if err != nil {
		log.Fatalf("Error getting webhook info: %v", err)
	}

	// 如果 Webhook 未设置或 URL 不匹配，则设置新的 Webhook
	url := TG_WEBHOOK_URL + bot.Token
	setupWebhook(bot, url)

	// 监听webhook是否有更新
	updates := bot.ListenForWebhook("/" + bot.Token)

	// 在goroutine中启动HTTP服务，避免阻塞消息处理
	go func() {
		log.Println("Listening on port", port, ".")
		if err := http.ListenAndServe("0.0.0.0:"+port, nil); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 处理消息
	for update := range updates {
		log.Printf("Received message: %v", update.Message)
		if update.Message == nil {
			continue
		}
		// 检查是否为新成员加入
		if update.Message.NewChatMembers != nil {
			tgbot.HandleNewMember(bot, update)
		}
		tgbot.HandleIncomingMessage(bot, update.Message)
	}
}

// setupWebhook 配置 Telegram Bot 的 Webhook
func setupWebhook(bot *tgbotapi.BotAPI, webhookURL string) {
	// 检查是否已经设置过 Webhook
	info, err := bot.GetWebhookInfo()
	if err != nil {
		log.Fatalf("Error getting webhook info: %v", err)
	}

	// 如果 Webhook 未设置或 URL 不匹配，则设置新的 Webhook
	if info.URL == "" || info.URL != webhookURL {
		createWebhook(bot, webhookURL)
	} else {
		log.Println("Webhook is already set to the correct URL:", info.URL)
		// 重新设置 Webhook 以确保配置正确
		resetWebhook(bot, webhookURL)
	}
}

// createWebhook 创建新的 Webhook
func createWebhook(bot *tgbotapi.BotAPI, url string) {
	wh, err := tgbotapi.NewWebhook(url)
	if err != nil {
		log.Fatalf("Error creating webhook: %v", err)
	}

	_, err = bot.Request(wh)
	if err != nil {
		log.Fatalf("Error setting webhook: %v", err)
	}
	log.Println("Webhook set successfully")
}

// resetWebhook 重置现有的 Webhook
func resetWebhook(bot *tgbotapi.BotAPI, url string) {
	// 删除旧的 Webhook
	deleteWh := tgbotapi.DeleteWebhookConfig{}
	_, err := bot.Request(deleteWh)
	if err != nil {
		log.Printf("Failed to delete webhook: %v", err)
	}

	// 创建新的 Webhook
	createWebhook(bot, url)
}
