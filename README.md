# 静坛使者 Bot

一个强大的 Telegram 群组管理机器人，用于自动监控和管理群组消息。

## 功能特性

- 🔍 **关键词过滤**：自动检测并处理包含敏感关键词的消息
- 📊 **用户行为跟踪**：记录用户在群组中的消息数量
- ⚠️ **智能警告系统**：根据用户活跃度采取不同措施
- 🤖 **AI 内容审核**：使用 Gemini AI 检测生僻字和故意错字的广告/违规内容
- 👮 **管理员控制**：仅群组管理员可以操作封禁和解除警告按钮
- 💾 **数据持久化**：使用 SQLite 数据库存储用户数据和封禁记录
- 🔓 **解除封禁**：封禁消息带有解除封禁按钮，管理员可一键解封

## 工作原理

### 关键词匹配
- 从 `rules/` 文件夹中加载所有 `.txt` 文件
- 每个文件每行一个关键词
- 自动匹配群组消息中的关键词

### 用户分级处理
1. **新用户（消息数 < 阈值）**：
   - 匹配到关键词 → 直接封禁并踢出群组
   - 包含生僻字/故意错字 → 调用 AI 判断是否为广告

2. **活跃用户（消息数 ≥ 阈值）**：
   - 匹配到关键词 → 删除消息并发送警告
   - 警告次数超限 → 踢出群组

### 警告系统
- 显示匹配到的关键词
- 提供"移除警告"按钮（每条消息只能取消一次）
- 提供"封禁用户"按钮
- 封禁后自动显示"解除封禁"按钮
- 所有按钮仅管理员可操作

### 数据持久化
- 使用 SQLite 数据库存储所有数据
- 用户消息统计、警告记录、封禁记录永久保存
- Bot 重启后数据不丢失
- 数据库文件位于 `data/bot.db`

## 快速开始

### 方法一：使用自动设置脚本（推荐）

```bash
# 运行设置脚本
./setup.sh
```

脚本会自动完成：
- 创建配置文件
- 安装依赖
- 编译程序

### 方法二：手动设置

#### 1. 克隆项目
```bash
git clone <repository-url>
cd JingtanShizheBot
```

#### 2. 配置文件
```bash
cp config.example.yaml config.yaml
vim config.yaml  # 或使用其他编辑器
```

填入你的配置：
```yaml
telegram:
  bot_token: "YOUR_BOT_TOKEN"        # 从 @BotFather 获取

gemini:
  api_key: "YOUR_GEMINI_API_KEY"     # Google AI Studio 获取
  model: "gemini-1.5-flash"

settings:
  min_messages_threshold: 5          # 新用户阈值
  max_warnings: 3                    # 最大警告次数
  enable_ai_check: true              # 启用 AI 检测
```

#### 3. 添加关键词规则
规则文件已包含示例关键词，你可以直接编辑：

```bash
vim rules/example.txt    # 编辑自定义关键词
```

**📚 推荐敏感词库**

我们推荐使用 [Sensitive-lexicon](https://github.com/konsheng/Sensitive-lexicon) 中文敏感词库，这是一个持续更新的开源项目，涵盖政治、色情、暴力等多个领域，包含数万条敏感词汇。

快速导入敏感词库：
```bash
# 克隆敏感词库
git clone https://github.com/konsheng/Sensitive-lexicon.git /tmp/sensitive

# 复制词库到 rules 目录（选择你需要的分类）
cp /tmp/sensitive/Organized/politics.txt rules/politics.txt
cp /tmp/sensitive/Organized/porn.txt rules/porn.txt
cp /tmp/sensitive/Organized/violence.txt rules/violence.txt

# 或者使用整合后的完整词库
cp /tmp/sensitive/Vocabulary/sensitive_words.txt rules/sensitive.txt
```

#### 4. 安装依赖和运行
```bash
# 使用 Makefile
make install    # 安装依赖
make run        # 编译并运行

# 或手动执行
go mod tidy
go build -o JingtanShizheBot
./JingtanShizheBot
```

## 配置说明

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `min_messages_threshold` | 新用户消息数阈值 | 5 |
| `max_warnings` | 最大警告次数 | 3 |
| `enable_ai_check` | 是否启用 AI 检测 | true |

## 获取 API 密钥

### Telegram Bot Token
1. 在 Telegram 中找到 [@BotFather](https://t.me/BotFather)
2. 发送 `/newbot` 创建新 Bot
3. 按提示设置 Bot 名称和用户名
4. 获取 Bot Token

### Gemini API Key
1. 访问 [Google AI Studio](https://makersuite.google.com/app/apikey)
2. 登录 Google 账号
3. 创建 API Key

## 相关资源

- 📚 [Sensitive-lexicon](https://github.com/konsheng/Sensitive-lexicon) - 推荐的中文敏感词库
- 🤖 [Google AI Studio](https://makersuite.google.com/app/apikey) - 获取 Gemini API Key
- 📖 [Telegram Bot API](https://core.telegram.org/bots/api) - 官方 API 文档

## 许可证

MIT License
