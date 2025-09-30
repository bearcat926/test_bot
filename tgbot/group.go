package tgbot

import (
	"log"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// 黑名单示例（实际使用中应从数据库/文件加载）
var blacklistedUsers = map[int64]bool{
	123456789: true, // 示例黑名单ID
	987654321: true, // 示例黑名单ID
}

// 处理新成员加入事件
func HandleNewMember(bot *tgbotapi.BotAPI, update tgbotapi.Update) {
	chatID := update.Message.Chat.ID
	newMembers := update.Message.NewChatMembers

	// 遍历新加入的成员
	for _, member := range newMembers {
		log.Printf("新成员: %s(%d) 已加入群组, 姓名：%s %s",
			member.UserName,
			member.ID,
			member.FirstName,
			member.LastName)

		// 检查是否在黑名单
		if isBlacklisted(member.ID) {
			// 从群组中移除黑名单用户
			kickMember(bot, chatID, member.ID)
			// 发送通知消息
			sendMessage(bot, chatID,
				"⚠️ 检测到黑名单用户 "+member.UserName+", 已自动移除！")
			continue
		}

		// 发送欢迎消息
		welcomeMessage := "欢迎 " + member.UserName + " 加入群组！\n\n" +
			"请遵守群规，享受愉快的交流体验！\n\n" +
			"📌 重要提示：本群禁止广告、刷屏和不当言论"

		sendMessage(bot, chatID, welcomeMessage)

		// 可选：执行其他操作（如发送验证消息）
		// sendVerificationMessage(bot, chatID, member.ID)
	}
}

// 检查用户是否在黑名单
func isBlacklisted(userID int64) bool {
	return blacklistedUsers[userID]
}

// 从群组中移除用户
func kickMember(bot *tgbotapi.BotAPI, chatID int64, userID int64) {
	banConfig := tgbotapi.BanChatMemberConfig{
		ChatMemberConfig: tgbotapi.ChatMemberConfig{
			ChatID: chatID,
			UserID: userID,
		},
	}

	// 执行封禁操作（相当于踢出）
	_, err := bot.Request(banConfig)
	if err != nil {
		log.Printf("踢出用户失败: %v", err)
	}
}

// 发送消息
func sendMessage(bot *tgbotapi.BotAPI, chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	msg.ParseMode = "Markdown" // 支持Markdown格式
	_, err := bot.Send(msg)
	if err != nil {
		log.Printf("发送消息失败: %v", err)
	}
}

// 可选：发送验证消息（示例）
func sendVerificationMessage(bot *tgbotapi.BotAPI, chatID int64, userID int64) {
	verificationCode := generateVerificationCode()

	// 注意：这里 member 未定义，需要获取用户信息或传入用户数据
	msg := tgbotapi.NewMessage(chatID,
		"欢迎新成员！\n\n"+
			"请回复以下验证码以完成验证：\n\n"+
			"【验证码】"+verificationCode)

	// 保存验证码到数据库（示例）
	saveVerificationCode(userID, verificationCode)

	_, err := bot.Send(msg)
	if err != nil {
		log.Printf("发送验证消息失败: %v", err)
	}
}

// 生成随机验证码（实际应用中应使用安全的随机数生成器）
func generateVerificationCode() string {
	// 简单实现（实际应使用更安全的生成方式）
	return "123456"
}

// 保存验证码（示例）
func saveVerificationCode(userID int64, code string) {
	// 实际应用中应保存到数据库
	log.Printf("保存验证码 %s 对于用户 %d", code, userID)
}
