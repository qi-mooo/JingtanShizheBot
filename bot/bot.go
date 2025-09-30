package bot

import (
	"JingtanShizheBot/ai"
	"JingtanShizheBot/config"
	"JingtanShizheBot/rules"
	"JingtanShizheBot/storage"
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// Bot 机器人实例
type Bot struct {
	api      *tgbotapi.BotAPI
	config   *config.Config
	rules    *rules.RuleManager
	storage  *storage.Storage
	aiClient *ai.GeminiClient
}

// NewBot 创建新的机器人实例
func NewBot(cfg *config.Config, rulesMgr *rules.RuleManager, store *storage.Storage, aiClient *ai.GeminiClient) (*Bot, error) {
	bot, err := tgbotapi.NewBotAPI(cfg.Telegram.BotToken)
	if err != nil {
		return nil, fmt.Errorf("创建 Telegram Bot 失败: %w", err)
	}

	bot.Debug = false
	log.Printf("已授权账号: %s", bot.Self.UserName)

	return &Bot{
		api:      bot,
		config:   cfg,
		rules:    rulesMgr,
		storage:  store,
		aiClient: aiClient,
	}, nil
}

// Start 启动机器人
func (b *Bot) Start() error {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := b.api.GetUpdatesChan(u)

	log.Println("机器人已启动，开始监听消息...")

	for update := range updates {
		// 处理消息
		if update.Message != nil {
			go b.handleMessage(update.Message)
		}

		// 处理按钮回调
		if update.CallbackQuery != nil {
			go b.handleCallback(update.CallbackQuery)
		}
	}

	return nil
}

// handleMessage 处理消息
func (b *Bot) handleMessage(message *tgbotapi.Message) {
	// 只处理群组消息
	if !message.Chat.IsGroup() && !message.Chat.IsSuperGroup() {
		return
	}

	// 忽略机器人自己的消息
	if message.From.IsBot {
		return
	}

	// 忽略命令消息
	if message.IsCommand() {
		return
	}

	// 只处理文本消息
	if message.Text == "" {
		return
	}

	chatID := message.Chat.ID
	userID := message.From.ID

	// 增加消息计数
	msgCount := b.storage.IncrementMessageCount(chatID, userID)

	// 检查关键词匹配
	if matched, keyword := b.rules.MatchKeyword(message.Text); matched {
		b.handleKeywordMatch(message, msgCount, keyword)
		return
	}

	// 如果启用了 AI 检测且用户消息数少于阈值
	if b.config.Settings.EnableAICheck && msgCount < b.config.Settings.MinMessagesThreshold {
		if ai.ShouldCheckWithAI(message.Text) {
			b.handleAICheck(message)
		}
	}
}

// handleKeywordMatch 处理关键词匹配
func (b *Bot) handleKeywordMatch(message *tgbotapi.Message, msgCount int, keyword string) {
	chatID := message.Chat.ID
	userID := message.From.ID
	username := b.getUserName(message.From)

	// 新用户：直接封禁
	if msgCount < b.config.Settings.MinMessagesThreshold {
		b.banUser(chatID, userID, username, fmt.Sprintf("新用户发送违规内容（关键词：%s）", keyword), 0)
		b.deleteMessage(chatID, message.MessageID)
		return
	}

	// 活跃用户：删除消息并警告
	b.deleteMessage(chatID, message.MessageID)

	warningCount := b.storage.IncrementWarningCount(chatID, userID)

	// 检查是否超过最大警告次数
	if warningCount > b.config.Settings.MaxWarnings {
		b.kickUser(chatID, userID, username, fmt.Sprintf("警告次数超过限制（%d次）", b.config.Settings.MaxWarnings))
		return
	}

	// 发送警告消息
	b.sendWarning(message, keyword, warningCount)
}

// handleAICheck 使用 AI 检查消息
func (b *Bot) handleAICheck(message *tgbotapi.Message) {
	ctx := context.Background()
	isViolation, reason, err := b.aiClient.IsSpamOrViolation(ctx, message.Text)

	if err != nil {
		log.Printf("AI 检测失败: %v", err)
		return
	}

	if isViolation {
		chatID := message.Chat.ID
		userID := message.From.ID
		username := b.getUserName(message.From)

		b.banUser(chatID, userID, username, fmt.Sprintf("AI 检测到违规内容：%s", reason), 0)
		b.deleteMessage(chatID, message.MessageID)
	}
}

// sendWarning 发送警告消息
func (b *Bot) sendWarning(message *tgbotapi.Message, keyword string, warningCount int) {
	chatID := message.Chat.ID
	userID := message.From.ID
	username := b.getUserName(message.From)

	warningText := fmt.Sprintf(
		"⚠️ 警告 ⚠️\n\n"+
			"用户：%s\n"+
			"匹配关键词：%s\n"+
			"当前警告次数：%d/%d\n\n"+
			"请遵守群规，再次违规将被移出群组。",
		username,
		keyword,
		warningCount,
		b.config.Settings.MaxWarnings,
	)

	// 创建按钮
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("移除警告", fmt.Sprintf("remove_%d_%d", chatID, userID)),
			tgbotapi.NewInlineKeyboardButtonData("封禁用户", fmt.Sprintf("ban_%d_%d", chatID, userID)),
		),
	)

	msg := tgbotapi.NewMessage(chatID, warningText)
	msg.ReplyMarkup = keyboard

	sentMsg, err := b.api.Send(msg)
	if err != nil {
		log.Printf("发送警告消息失败: %v", err)
		return
	}

	// 保存警告信息
	warningInfo := &storage.WarningInfo{
		UserKey: storage.UserKey{
			ChatID: chatID,
			UserID: userID,
		},
		Keyword:       keyword,
		MessageID:     message.MessageID,
		WarningMsgID:  sentMsg.MessageID,
		CancelClicked: false,
	}
	b.storage.AddWarning(sentMsg.MessageID, warningInfo)
}

// handleCallback 处理按钮回调
func (b *Bot) handleCallback(callback *tgbotapi.CallbackQuery) {
	chatID := callback.Message.Chat.ID

	// 检查是否为管理员
	if !b.isAdmin(chatID, callback.From.ID) {
		b.answerCallback(callback.ID, "❌ 只有管理员才能操作此按钮")
		return
	}

	data := callback.Data
	parts := strings.Split(data, "_")

	if len(parts) < 3 {
		return
	}

	action := parts[0]
	targetChatID, _ := strconv.ParseInt(parts[1], 10, 64)
	targetUserID, _ := strconv.ParseInt(parts[2], 10, 64)

	switch action {
	case "remove":
		b.handleRemoveWarning(callback, targetChatID, targetUserID)
	case "ban":
		b.handleBanUser(callback, targetChatID, targetUserID)
	case "unban":
		b.handleUnbanUser(callback, targetChatID, targetUserID)
	}
}

// handleRemoveWarning 处理移除警告
func (b *Bot) handleRemoveWarning(callback *tgbotapi.CallbackQuery, chatID, userID int64) {
	warningMsgID := callback.Message.MessageID

	// 检查是否已经点击过
	if !b.storage.MarkWarningCancelled(warningMsgID) {
		b.answerCallback(callback.ID, "❌ 该警告已被取消过")
		return
	}

	// 减少警告计数
	newCount := b.storage.DecrementWarningCount(chatID, userID)

	// 更新消息
	newText := callback.Message.Text + "\n\n✅ 警告已被管理员移除"
	edit := tgbotapi.NewEditMessageText(chatID, warningMsgID, newText)
	edit.ReplyMarkup = nil // 移除按钮
	b.api.Send(edit)

	b.answerCallback(callback.ID, fmt.Sprintf("✅ 已移除警告，当前警告次数：%d", newCount))
}

// handleBanUser 处理封禁用户
func (b *Bot) handleBanUser(callback *tgbotapi.CallbackQuery, chatID, userID int64) {
	_, exists := b.storage.GetWarning(callback.Message.MessageID)
	if !exists {
		b.answerCallback(callback.ID, "❌ 警告信息不存在")
		return
	}

	username := fmt.Sprintf("用户 %d", userID)

	// 封禁用户
	if b.banUser(chatID, userID, username, "管理员手动封禁", callback.From.ID) {
		// 更新消息
		newText := callback.Message.Text + "\n\n🚫 用户已被管理员封禁"
		edit := tgbotapi.NewEditMessageText(chatID, callback.Message.MessageID, newText)
		edit.ReplyMarkup = nil
		b.api.Send(edit)

		b.answerCallback(callback.ID, "✅ 已封禁用户")
	} else {
		b.answerCallback(callback.ID, "❌ 封禁失败")
	}
}

// handleUnbanUser 处理解除封禁
func (b *Bot) handleUnbanUser(callback *tgbotapi.CallbackQuery, chatID, userID int64) {
	// 获取封禁记录
	bannedUser, exists := b.storage.GetBannedUserByMsgID(callback.Message.MessageID)
	if !exists {
		b.answerCallback(callback.ID, "❌ 未找到封禁记录")
		return
	}

	// 检查是否已解除封禁
	if bannedUser.UnbannedAt != nil {
		b.answerCallback(callback.ID, "❌ 该用户已被解除封禁")
		return
	}

	// 解除封禁
	unban := tgbotapi.UnbanChatMemberConfig{
		ChatMemberConfig: tgbotapi.ChatMemberConfig{
			ChatID: chatID,
			UserID: userID,
		},
		OnlyIfBanned: true,
	}

	_, err := b.api.Request(unban)
	if err != nil {
		log.Printf("解除封禁失败: %v", err)
		b.answerCallback(callback.ID, "❌ 解除封禁失败")
		return
	}

	// 标记为已解除封禁
	if err := b.storage.MarkUserUnbanned(chatID, userID); err != nil {
		log.Printf("更新解封状态失败: %v", err)
	}

	// 更新消息
	newText := callback.Message.Text + fmt.Sprintf("\n\n✅ 已由管理员 %s 解除封禁", b.getUserNameFromID(callback.From))
	edit := tgbotapi.NewEditMessageText(chatID, callback.Message.MessageID, newText)
	edit.ReplyMarkup = nil
	b.api.Send(edit)

	log.Printf("已解除封禁: 用户 %d, 操作者: %d", userID, callback.From.ID)
	b.answerCallback(callback.ID, "✅ 已解除封禁")
}

// banUser 封禁用户
func (b *Bot) banUser(chatID, userID int64, username, reason string, bannedBy int64) bool {
	// 封禁用户
	ban := tgbotapi.BanChatMemberConfig{
		ChatMemberConfig: tgbotapi.ChatMemberConfig{
			ChatID: chatID,
			UserID: userID,
		},
	}

	_, err := b.api.Request(ban)
	if err != nil {
		log.Printf("封禁用户失败: %v", err)
		return false
	}

	// 清除用户数据
	b.storage.ClearUserData(chatID, userID)

	// 发送通知（带解除封禁按钮）
	notifyText := fmt.Sprintf("🚫 已封禁 %s\n原因：%s", username, reason)

	// 创建解除封禁按钮
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("✅ 解除封禁", fmt.Sprintf("unban_%d_%d", chatID, userID)),
		),
	)

	msg := tgbotapi.NewMessage(chatID, notifyText)
	msg.ReplyMarkup = keyboard

	sentMsg, err := b.api.Send(msg)
	if err != nil {
		log.Printf("发送封禁通知失败: %v", err)
	} else {
		// 保存封禁记录
		if err := b.storage.AddBannedUser(chatID, userID, username, reason, bannedBy, sentMsg.MessageID); err != nil {
			log.Printf("保存封禁记录失败: %v", err)
		}
	}

	log.Printf("已封禁用户: %s (ID: %d), 原因: %s", username, userID, reason)
	return true
}

// kickUser 踢出用户（不封禁，可重新加入）
func (b *Bot) kickUser(chatID, userID int64, username, reason string) bool {
	// 先踢出
	kick := tgbotapi.KickChatMemberConfig{
		ChatMemberConfig: tgbotapi.ChatMemberConfig{
			ChatID: chatID,
			UserID: userID,
		},
	}

	_, err := b.api.Request(kick)
	if err != nil {
		log.Printf("踢出用户失败: %v", err)
		return false
	}

	// 解除封禁（允许重新加入）
	unban := tgbotapi.UnbanChatMemberConfig{
		ChatMemberConfig: tgbotapi.ChatMemberConfig{
			ChatID: chatID,
			UserID: userID,
		},
		OnlyIfBanned: true,
	}
	b.api.Request(unban)

	// 清除用户数据
	b.storage.ClearUserData(chatID, userID)

	// 发送通知
	msg := tgbotapi.NewMessage(chatID, fmt.Sprintf("👋 已移除 %s\n原因：%s", username, reason))
	b.api.Send(msg)

	log.Printf("已踢出用户: %s (ID: %d), 原因: %s", username, userID, reason)
	return true
}

// deleteMessage 删除消息
func (b *Bot) deleteMessage(chatID int64, messageID int) {
	delete := tgbotapi.NewDeleteMessage(chatID, messageID)
	_, err := b.api.Request(delete)
	if err != nil {
		log.Printf("删除消息失败: %v", err)
	}
}

// isAdmin 检查用户是否为管理员
func (b *Bot) isAdmin(chatID, userID int64) bool {
	config := tgbotapi.GetChatMemberConfig{
		ChatConfigWithUser: tgbotapi.ChatConfigWithUser{
			ChatID: chatID,
			UserID: userID,
		},
	}
	member, err := b.api.GetChatMember(config)
	if err != nil {
		log.Printf("获取用户信息失败: %v", err)
		return false
	}

	return member.IsAdministrator() || member.IsCreator()
}

// getUserName 获取用户显示名称
func (b *Bot) getUserName(user *tgbotapi.User) string {
	if user.UserName != "" {
		return "@" + user.UserName
	}

	name := user.FirstName
	if user.LastName != "" {
		name += " " + user.LastName
	}

	if name == "" {
		return fmt.Sprintf("用户 %d", user.ID)
	}

	return name
}

// getUserNameFromID 通过 User 对象获取用户显示名称
func (b *Bot) getUserNameFromID(user *tgbotapi.User) string {
	return b.getUserName(user)
}

// answerCallback 回复回调查询
func (b *Bot) answerCallback(callbackID, text string) {
	callback := tgbotapi.NewCallback(callbackID, text)
	b.api.Request(callback)
}
