package rules

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// RuleManager 规则管理器
type RuleManager struct {
	keywords map[string]bool // 关键词集合
	mu       sync.RWMutex
}

// NewRuleManager 创建新的规则管理器
func NewRuleManager() *RuleManager {
	return &RuleManager{
		keywords: make(map[string]bool),
	}
}

// LoadRules 从指定目录加载所有规则文件
func (rm *RuleManager) LoadRules(rulesDir string) error {
	// 确保规则目录存在
	if _, err := os.Stat(rulesDir); os.IsNotExist(err) {
		if err := os.MkdirAll(rulesDir, 0755); err != nil {
			return fmt.Errorf("创建规则目录失败: %w", err)
		}
		return nil
	}

	// 查找所有 .txt 文件
	pattern := filepath.Join(rulesDir, "*.txt")
	files, err := filepath.Glob(pattern)
	if err != nil {
		return fmt.Errorf("查找规则文件失败: %w", err)
	}

	if len(files) == 0 {
		fmt.Println("警告: 未找到任何规则文件")
		return nil
	}

	rm.mu.Lock()
	defer rm.mu.Unlock()

	// 清空现有关键词
	rm.keywords = make(map[string]bool)

	// 加载每个文件
	totalKeywords := 0
	for _, file := range files {
		count, err := rm.loadFile(file)
		if err != nil {
			fmt.Printf("加载规则文件 %s 失败: %v\n", file, err)
			continue
		}
		totalKeywords += count
		fmt.Printf("从 %s 加载了 %d 个关键词\n", filepath.Base(file), count)
	}

	fmt.Printf("总共加载了 %d 个关键词\n", totalKeywords)
	return nil
}

// loadFile 加载单个规则文件
func (rm *RuleManager) loadFile(path string) (int, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	count := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		// 忽略空行和注释行
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rm.keywords[line] = true
		count++
	}

	if err := scanner.Err(); err != nil {
		return count, err
	}

	return count, nil
}

// MatchKeyword 检查文本是否包含关键词
func (rm *RuleManager) MatchKeyword(text string) (matched bool, keyword string) {
	rm.mu.RLock()
	defer rm.mu.RUnlock()

	for kw := range rm.keywords {
		if strings.Contains(text, kw) {
			return true, kw
		}
	}
	return false, ""
}

// GetKeywordCount 获取关键词总数
func (rm *RuleManager) GetKeywordCount() int {
	rm.mu.RLock()
	defer rm.mu.RUnlock()
	return len(rm.keywords)
}

// ReloadRules 重新加载规则
func (rm *RuleManager) ReloadRules(rulesDir string) error {
	return rm.LoadRules(rulesDir)
}
