package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 主配置结构
type Config struct {
	Telegram TelegramConfig `yaml:"telegram"`
	Gemini   GeminiConfig   `yaml:"gemini"`
	Settings Settings       `yaml:"settings"`
}

// TelegramConfig Telegram 相关配置
type TelegramConfig struct {
	BotToken string `yaml:"bot_token"`
}

// GeminiConfig Gemini AI 相关配置
type GeminiConfig struct {
	APIKey string `yaml:"api_key"`
	Model  string `yaml:"model"`
}

// Settings 机器人行为设置
type Settings struct {
	MinMessagesThreshold int  `yaml:"min_messages_threshold"` // 新用户阈值
	MaxWarnings          int  `yaml:"max_warnings"`           // 最大警告次数
	EnableAICheck        bool `yaml:"enable_ai_check"`        // 启用 AI 检测
}

// LoadConfig 加载配置文件
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 验证必要配置
	if config.Telegram.BotToken == "" {
		return nil, fmt.Errorf("Telegram bot_token 未配置")
	}

	if config.Settings.EnableAICheck && config.Gemini.APIKey == "" {
		return nil, fmt.Errorf("启用了 AI 检测但未配置 Gemini API Key")
	}

	// 设置默认值
	if config.Settings.MinMessagesThreshold == 0 {
		config.Settings.MinMessagesThreshold = 5
	}
	if config.Settings.MaxWarnings == 0 {
		config.Settings.MaxWarnings = 3
	}
	if config.Gemini.Model == "" {
		config.Gemini.Model = "gemini-1.5-flash"
	}

	return &config, nil
}
