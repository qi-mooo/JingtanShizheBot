package storage

import (
	"JingtanShizheBot/database"
	"database/sql"
	"fmt"
	"time"
)

// UserKey 用户唯一标识（群组ID + 用户ID）
type UserKey struct {
	ChatID int64
	UserID int64
}

func (uk UserKey) String() string {
	return fmt.Sprintf("%d_%d", uk.ChatID, uk.UserID)
}

// UserStats 用户统计信息
type UserStats struct {
	MessageCount int
	WarningCount int
}

// WarningInfo 警告信息
type WarningInfo struct {
	ID            int64
	UserKey       UserKey
	Keyword       string
	MessageID     int
	WarningMsgID  int
	CancelClicked bool
	CreatedAt     time.Time
}

// BannedUser 封禁用户信息
type BannedUser struct {
	ID         int64
	ChatID     int64
	UserID     int64
	Username   string
	Reason     string
	BannedBy   int64
	BanMsgID   int
	BannedAt   time.Time
	UnbannedAt *time.Time
}

// Storage 数据存储管理器
type Storage struct {
	db *database.DB
}

// NewStorage 创建新的存储管理器
func NewStorage(db *database.DB) *Storage {
	return &Storage{db: db}
}

// IncrementMessageCount 增加用户消息计数
func (s *Storage) IncrementMessageCount(chatID, userID int64) int {
	conn := s.db.GetConn()

	// 插入或更新
	_, err := conn.Exec(`
		INSERT INTO user_stats (chat_id, user_id, message_count, warning_count)
		VALUES (?, ?, 1, 0)
		ON CONFLICT(chat_id, user_id) DO UPDATE SET
			message_count = message_count + 1,
			updated_at = CURRENT_TIMESTAMP
	`, chatID, userID)

	if err != nil {
		fmt.Printf("增加消息计数失败: %v\n", err)
		return 0
	}

	return s.GetMessageCount(chatID, userID)
}

// GetMessageCount 获取用户消息计数
func (s *Storage) GetMessageCount(chatID, userID int64) int {
	conn := s.db.GetConn()

	var count int
	err := conn.QueryRow(`
		SELECT message_count FROM user_stats
		WHERE chat_id = ? AND user_id = ?
	`, chatID, userID).Scan(&count)

	if err == sql.ErrNoRows {
		return 0
	}
	if err != nil {
		fmt.Printf("获取消息计数失败: %v\n", err)
		return 0
	}

	return count
}

// IncrementWarningCount 增加用户警告计数
func (s *Storage) IncrementWarningCount(chatID, userID int64) int {
	conn := s.db.GetConn()

	_, err := conn.Exec(`
		INSERT INTO user_stats (chat_id, user_id, message_count, warning_count)
		VALUES (?, ?, 0, 1)
		ON CONFLICT(chat_id, user_id) DO UPDATE SET
			warning_count = warning_count + 1,
			updated_at = CURRENT_TIMESTAMP
	`, chatID, userID)

	if err != nil {
		fmt.Printf("增加警告计数失败: %v\n", err)
		return 0
	}

	return s.GetWarningCount(chatID, userID)
}

// DecrementWarningCount 减少用户警告计数
func (s *Storage) DecrementWarningCount(chatID, userID int64) int {
	conn := s.db.GetConn()

	_, err := conn.Exec(`
		UPDATE user_stats
		SET warning_count = MAX(0, warning_count - 1),
		    updated_at = CURRENT_TIMESTAMP
		WHERE chat_id = ? AND user_id = ?
	`, chatID, userID)

	if err != nil {
		fmt.Printf("减少警告计数失败: %v\n", err)
	}

	return s.GetWarningCount(chatID, userID)
}

// GetWarningCount 获取用户警告计数
func (s *Storage) GetWarningCount(chatID, userID int64) int {
	conn := s.db.GetConn()

	var count int
	err := conn.QueryRow(`
		SELECT warning_count FROM user_stats
		WHERE chat_id = ? AND user_id = ?
	`, chatID, userID).Scan(&count)

	if err == sql.ErrNoRows {
		return 0
	}
	if err != nil {
		fmt.Printf("获取警告计数失败: %v\n", err)
		return 0
	}

	return count
}

// AddWarning 添加警告信息
func (s *Storage) AddWarning(warningMsgID int, info *WarningInfo) {
	conn := s.db.GetConn()

	_, err := conn.Exec(`
		INSERT OR REPLACE INTO warnings (chat_id, user_id, keyword, message_id, warning_msg_id, cancel_clicked)
		VALUES (?, ?, ?, ?, ?, ?)
	`, info.UserKey.ChatID, info.UserKey.UserID, info.Keyword, info.MessageID, warningMsgID, 0)

	if err != nil {
		fmt.Printf("添加警告信息失败: %v\n", err)
	}
}

// GetWarning 获取警告信息
func (s *Storage) GetWarning(warningMsgID int) (*WarningInfo, bool) {
	conn := s.db.GetConn()

	var info WarningInfo
	var cancelClicked int

	err := conn.QueryRow(`
		SELECT id, chat_id, user_id, keyword, message_id, warning_msg_id, cancel_clicked, created_at
		FROM warnings
		WHERE warning_msg_id = ?
	`, warningMsgID).Scan(&info.ID, &info.UserKey.ChatID, &info.UserKey.UserID,
		&info.Keyword, &info.MessageID, &info.WarningMsgID, &cancelClicked, &info.CreatedAt)

	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		fmt.Printf("获取警告信息失败: %v\n", err)
		return nil, false
	}

	info.CancelClicked = cancelClicked == 1
	return &info, true
}

// MarkWarningCancelled 标记警告已取消
func (s *Storage) MarkWarningCancelled(warningMsgID int) bool {
	conn := s.db.GetConn()

	result, err := conn.Exec(`
		UPDATE warnings
		SET cancel_clicked = 1
		WHERE warning_msg_id = ? AND cancel_clicked = 0
	`, warningMsgID)

	if err != nil {
		fmt.Printf("标记警告失败: %v\n", err)
		return false
	}

	rows, _ := result.RowsAffected()
	return rows > 0
}

// IsWarningCancelled 检查警告是否已取消
func (s *Storage) IsWarningCancelled(warningMsgID int) bool {
	info, exists := s.GetWarning(warningMsgID)
	if !exists {
		return false
	}
	return info.CancelClicked
}

// RemoveWarning 删除警告信息
func (s *Storage) RemoveWarning(warningMsgID int) {
	conn := s.db.GetConn()

	_, err := conn.Exec(`DELETE FROM warnings WHERE warning_msg_id = ?`, warningMsgID)
	if err != nil {
		fmt.Printf("删除警告信息失败: %v\n", err)
	}
}

// ClearUserData 清除用户数据
func (s *Storage) ClearUserData(chatID, userID int64) {
	conn := s.db.GetConn()

	_, err := conn.Exec(`DELETE FROM user_stats WHERE chat_id = ? AND user_id = ?`, chatID, userID)
	if err != nil {
		fmt.Printf("清除用户数据失败: %v\n", err)
	}

	_, err = conn.Exec(`DELETE FROM warnings WHERE chat_id = ? AND user_id = ?`, chatID, userID)
	if err != nil {
		fmt.Printf("清除警告数据失败: %v\n", err)
	}
}

// AddBannedUser 添加封禁用户记录
func (s *Storage) AddBannedUser(chatID, userID int64, username, reason string, bannedBy int64, banMsgID int) error {
	conn := s.db.GetConn()

	_, err := conn.Exec(`
		INSERT OR REPLACE INTO banned_users (chat_id, user_id, username, reason, banned_by, ban_msg_id, banned_at)
		VALUES (?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
	`, chatID, userID, username, reason, bannedBy, banMsgID)

	return err
}

// GetBannedUser 获取封禁用户信息
func (s *Storage) GetBannedUser(chatID, userID int64) (*BannedUser, bool) {
	conn := s.db.GetConn()

	var user BannedUser
	var unbannedAt sql.NullTime

	err := conn.QueryRow(`
		SELECT id, chat_id, user_id, username, reason, banned_by, ban_msg_id, banned_at, unbanned_at
		FROM banned_users
		WHERE chat_id = ? AND user_id = ? AND unbanned_at IS NULL
	`, chatID, userID).Scan(&user.ID, &user.ChatID, &user.UserID, &user.Username,
		&user.Reason, &user.BannedBy, &user.BanMsgID, &user.BannedAt, &unbannedAt)

	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		fmt.Printf("获取封禁用户信息失败: %v\n", err)
		return nil, false
	}

	if unbannedAt.Valid {
		user.UnbannedAt = &unbannedAt.Time
	}

	return &user, true
}

// GetBannedUserByMsgID 通过消息ID获取封禁用户信息
func (s *Storage) GetBannedUserByMsgID(banMsgID int) (*BannedUser, bool) {
	conn := s.db.GetConn()

	var user BannedUser
	var unbannedAt sql.NullTime

	err := conn.QueryRow(`
		SELECT id, chat_id, user_id, username, reason, banned_by, ban_msg_id, banned_at, unbanned_at
		FROM banned_users
		WHERE ban_msg_id = ?
	`, banMsgID).Scan(&user.ID, &user.ChatID, &user.UserID, &user.Username,
		&user.Reason, &user.BannedBy, &user.BanMsgID, &user.BannedAt, &unbannedAt)

	if err == sql.ErrNoRows {
		return nil, false
	}
	if err != nil {
		fmt.Printf("获取封禁用户信息失败: %v\n", err)
		return nil, false
	}

	if unbannedAt.Valid {
		user.UnbannedAt = &unbannedAt.Time
	}

	return &user, true
}

// MarkUserUnbanned 标记用户已解除封禁
func (s *Storage) MarkUserUnbanned(chatID, userID int64) error {
	conn := s.db.GetConn()

	_, err := conn.Exec(`
		UPDATE banned_users
		SET unbanned_at = CURRENT_TIMESTAMP
		WHERE chat_id = ? AND user_id = ? AND unbanned_at IS NULL
	`, chatID, userID)

	return err
}

// IsBanned 检查用户是否被封禁
func (s *Storage) IsBanned(chatID, userID int64) bool {
	user, exists := s.GetBannedUser(chatID, userID)
	return exists && user.UnbannedAt == nil
}
