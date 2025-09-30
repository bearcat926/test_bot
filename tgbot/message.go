package tgbot

import (
	"log"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// HandleIncomingMessage 处理用户消息
func HandleIncomingMessage(bot *tgbotapi.BotAPI, message *tgbotapi.Message) {
	// 分析消息数据
	UserID := message.From.ID
	MessageID := message.MessageID
	GroupID := message.Chat.ID
	UserName := message.From.UserName
	//text := message.Text
	// 是否发送消息触发器
	var sendMsg bool
	if message.Chat != nil {
		sendMsg = true
	}
	if message.Chat.IsGroup() && !strings.Contains(message.Text, "@"+bot.Self.UserName) {
		sendMsg = false //普通群组，被@才回复
	}
	if message.Chat.IsSuperGroup() && !strings.Contains(message.Text, "@"+bot.Self.UserName) {
		sendMsg = false //超级群组，被@才回复
	}

	if sendMsg {
		// 定义回复信息的数组
		//replyMessages := []string{"你好,即将调用gpt3.5turbo的API"}
		//
		//if UserName == "viogami" {
		//	replyMessages[0] = "主人你好,即将为你调用gpt3.5turbo的API~"
		//}
		replyMessages := []string{"你好,很高兴为您服务"}

		if UserName == "KP" {
			replyMessages[0] = "主人你好,很高兴为您服务~"
		}

		// 调用ChatGPT API
		//gptResponse, err := chatgpt.InvokeChatGPTAPI(text)
		//if err != nil {
		//	log.Printf("Error calling ChatGPT API: %v", err)
		//	gptResponse = "gpt调用失败了😥 错误信息：\n" + err.Error()
		//}
		//replyMessages = append(replyMessages, gptResponse)

		// 遍历发送每条信息
		for _, replymessage := range replyMessages {
			//定义回复的message
			var msg tgbotapi.MessageConfig
			if message.Chat.IsSuperGroup() || message.Chat.IsGroup() {
				msg = tgbotapi.NewMessage(GroupID, replymessage)
			} else {
				msg = tgbotapi.NewMessage(UserID, replymessage)
			}
			msg.ReplyToMessageID = MessageID //@发信息的人回复
			_, err := bot.Send(msg)
			if err != nil {
				log.Println("Error sending message to user:", err)
			}
		}
	}
}
