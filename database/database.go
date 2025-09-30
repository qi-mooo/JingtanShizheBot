package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// DB 数据库连接
type DB struct {
	conn *sql.DB
}

// NewDB 创建新的数据库连接
func NewDB(dbPath string) (*DB, error) {
	// 确保数据目录存在
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("创建数据目录失败: %w", err)
		}
	}

	// 打开数据库
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 测试连接
	if err := conn.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	db := &DB{conn: conn}

	// 初始化表结构
	if err := db.initTables(); err != nil {
		return nil, fmt.Errorf("初始化数据表失败: %w", err)
	}

	return db, nil
}

// initTables 初始化数据表
func (db *DB) initTables() error {
	// 用户统计表
	userStatsTable := `
	CREATE TABLE IF NOT EXISTS user_stats (
		chat_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		message_count INTEGER DEFAULT 0,
		warning_count INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (chat_id, user_id)
	);`

	// 警告记录表
	warningsTable := `
	CREATE TABLE IF NOT EXISTS warnings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		chat_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		keyword TEXT NOT NULL,
		message_id INTEGER NOT NULL,
		warning_msg_id INTEGER NOT NULL,
		cancel_clicked INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(warning_msg_id)
	);`

	// 封禁记录表
	bannedUsersTable := `
	CREATE TABLE IF NOT EXISTS banned_users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		chat_id INTEGER NOT NULL,
		user_id INTEGER NOT NULL,
		username TEXT,
		reason TEXT,
		banned_by INTEGER,
		ban_msg_id INTEGER,
		banned_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		unbanned_at DATETIME,
		UNIQUE(chat_id, user_id)
	);`

	// 创建索引
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_user_stats_chat ON user_stats(chat_id);`,
		`CREATE INDEX IF NOT EXISTS idx_warnings_chat_user ON warnings(chat_id, user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_banned_chat_user ON banned_users(chat_id, user_id);`,
	}

	// 执行建表语句
	tables := []string{userStatsTable, warningsTable, bannedUsersTable}
	for _, table := range tables {
		if _, err := db.conn.Exec(table); err != nil {
			return err
		}
	}

	// 创建索引
	for _, idx := range indexes {
		if _, err := db.conn.Exec(idx); err != nil {
			return err
		}
	}

	return nil
}

// Close 关闭数据库连接
func (db *DB) Close() error {
	return db.conn.Close()
}

// GetConn 获取原始数据库连接
func (db *DB) GetConn() *sql.DB {
	return db.conn
}
