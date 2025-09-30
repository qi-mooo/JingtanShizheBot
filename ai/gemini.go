package ai

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// GeminiClient Gemini AI 客户端
type GeminiClient struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

// NewGeminiClient 创建新的 Gemini 客户端
func NewGeminiClient(apiKey, modelName string) (*GeminiClient, error) {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("创建 Gemini 客户端失败: %w", err)
	}

	model := client.GenerativeModel(modelName)
	model.SetTemperature(0.3) // 降低随机性，提高一致性

	return &GeminiClient{
		client: client,
		model:  model,
	}, nil
}

// Close 关闭客户端
func (gc *GeminiClient) Close() error {
	return gc.client.Close()
}

// ContainsRareChars 检测文本是否包含生僻字
func ContainsRareChars(text string) bool {
	rareCount := 0
	totalChars := 0

	for _, r := range text {
		// 只检查中文字符
		if unicode.Is(unicode.Han, r) {
			totalChars++
			// 检查是否为生僻字（简单实现：检查 Unicode 范围）
			// CJK Extension A, B, C, D, E, F 等扩展区域包含大量生僻字
			if (r >= 0x3400 && r <= 0x4DBF) || // CJK Extension A
				(r >= 0x20000 && r <= 0x2A6DF) || // CJK Extension B
				(r >= 0x2A700 && r <= 0x2B73F) || // CJK Extension C
				(r >= 0x2B740 && r <= 0x2B81F) || // CJK Extension D
				(r >= 0x2B820 && r <= 0x2CEAF) || // CJK Extension E
				(r >= 0x2CEB0 && r <= 0x2EBEF) { // CJK Extension F
				rareCount++
			}
		}
	}

	// 如果生僻字比例超过 20% 或有 3 个以上生僻字，认为可疑
	if totalChars > 0 {
		ratio := float64(rareCount) / float64(totalChars)
		return ratio > 0.2 || rareCount >= 3
	}

	return false
}

// ContainsIntentionalTypos 检测是否包含故意错字
func ContainsIntentionalTypos(text string) bool {
	// 常见的故意错字模式
	patterns := []string{
		`[a-zA-Z]{2,}`,           // 中文文本中夹杂过多英文
		`[^\u4e00-\u9fa5\s]{5,}`, // 连续5个以上非中文字符
		`[0-9]{8,}`,              // 长串数字
		`[^\w\s]{3,}`,            // 连续3个以上特殊符号
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, text); matched {
			// 检查是否有明显的分隔符或格式化字符
			if strings.ContainsAny(text, "·•·⋅∙◦") {
				return true
			}
		}
	}

	// 检查是否有重复字符（如：好好好、棒棒棒）
	if matched, _ := regexp.MatchString(`(.)\1{3,}`, text); matched {
		return true
	}

	return false
}

// IsSpamOrViolation 使用 AI 判断文本是否为广告或违规内容
func (gc *GeminiClient) IsSpamOrViolation(ctx context.Context, text string) (bool, string, error) {
	prompt := fmt.Sprintf(`请分析以下文本是否为广告、推广、违规内容或垃圾信息。

文本内容：
%s

请严格按照以下规则判断：
1. 如果是广告、推广、营销、引流等商业内容，判定为违规
2. 如果包含联系方式（微信、QQ、电话等）且有推广意图，判定为违规
3. 如果是诈骗、色情、暴力、政治敏感等违法内容，判定为违规
4. 如果故意使用生僻字、错别字来规避检测的广告，判定为违规
5. 普通聊天、正常交流、技术讨论等，判定为正常

请只回复以下格式之一：
违规：[原因]
正常

不要有其他任何额外文字。`, text)

	resp, err := gc.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return false, "", fmt.Errorf("调用 Gemini API 失败: %w", err)
	}

	if len(resp.Candidates) == 0 {
		return false, "", fmt.Errorf("Gemini API 返回空结果")
	}

	// 解析响应
	result := ""
	for _, part := range resp.Candidates[0].Content.Parts {
		if text, ok := part.(genai.Text); ok {
			result += string(text)
		}
	}

	result = strings.TrimSpace(result)

	// 判断结果
	if strings.HasPrefix(result, "违规") {
		reason := strings.TrimPrefix(result, "违规：")
		reason = strings.TrimPrefix(reason, "违规:")
		reason = strings.TrimSpace(reason)
		return true, reason, nil
	}

	return false, "", nil
}

// ShouldCheckWithAI 判断是否需要使用 AI 检查
func ShouldCheckWithAI(text string) bool {
	return ContainsRareChars(text) || ContainsIntentionalTypos(text)
}
