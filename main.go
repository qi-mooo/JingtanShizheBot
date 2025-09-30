package main

import (
	"JingtanShizheBot/ai"
	"JingtanShizheBot/bot"
	"JingtanShizheBot/config"
	"JingtanShizheBot/database"
	"JingtanShizheBot/rules"
	"JingtanShizheBot/storage"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.Println("=== 静坛使者 Bot ===")
	log.Println("正在启动...")

	// 加载配置
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	log.Println("✓ 配置加载成功")

	// 加载规则
	rulesMgr := rules.NewRuleManager()
	if err := rulesMgr.LoadRules("rules"); err != nil {
		log.Fatalf("加载规则失败: %v", err)
	}
	log.Printf("✓ 规则加载成功，共 %d 个关键词", rulesMgr.GetKeywordCount())

	// 初始化数据库
	db, err := database.NewDB("data/bot.db")
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	defer db.Close()
	log.Println("✓ 数据库初始化成功")

	// 创建存储
	store := storage.NewStorage(db)
	log.Println("✓ 存储初始化成功")

	// 创建 AI 客户端
	var aiClient *ai.GeminiClient
	if cfg.Settings.EnableAICheck {
		aiClient, err = ai.NewGeminiClient(cfg.Gemini.APIKey, cfg.Gemini.Model)
		if err != nil {
			log.Fatalf("创建 Gemini 客户端失败: %v", err)
		}
		defer aiClient.Close()
		log.Println("✓ Gemini AI 初始化成功")
	} else {
		log.Println("⚠ AI 检测已禁用")
	}

	// 创建机器人
	botInstance, err := bot.NewBot(cfg, rulesMgr, store, aiClient)
	if err != nil {
		log.Fatalf("创建机器人失败: %v", err)
	}
	log.Println("✓ Bot 初始化成功")

	// 启动机器人
	log.Println("\n========================================")
	log.Println("Bot 已启动，按 Ctrl+C 停止")
	log.Println("========================================")

	// 处理优雅退出
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan
		log.Println("\n正在停止 Bot...")
		os.Exit(0)
	}()

	// 启动
	if err := botInstance.Start(); err != nil {
		log.Fatalf("运行失败: %v", err)
	}
}
