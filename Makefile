.PHONY: help build run clean install dev download-rules

# 默认目标
help:
	@echo "可用命令："
	@echo "  make install         - 安装依赖"
	@echo "  make build           - 编译项目"
	@echo "  make run             - 运行项目"
	@echo "  make dev             - 开发模式运行（不编译）"
	@echo "  make clean           - 清理编译文件"
	@echo "  make download-rules  - 下载推荐的敏感词库"

# 安装依赖
install:
	go mod tidy
	go mod download

# 编译项目
build:
	go build -o JingtanShizheBot main.go

# 运行项目（需要先编译）
run: build
	./JingtanShizheBot

# 开发模式（直接运行不编译）
dev:
	go run main.go

# 清理编译文件
clean:
	rm -f JingtanShizheBot
	rm -f *.log

# 下载推荐的敏感词库
download-rules:
	@echo "正在下载 Sensitive-lexicon 敏感词库..."
	@git clone --depth=1 https://github.com/konsheng/Sensitive-lexicon.git /tmp/sensitive-lexicon
	@echo "可用的词库分类："
	@ls /tmp/sensitive-lexicon/Organized/ 2>/dev/null || true
	@echo ""
	@echo "手动复制需要的词库到 rules/ 目录："
	@echo "  cp /tmp/sensitive-lexicon/Organized/politics.txt rules/"
	@echo "  cp /tmp/sensitive-lexicon/Organized/porn.txt rules/"
	@echo "  cp /tmp/sensitive-lexicon/Organized/violence.txt rules/"
	@echo ""
	@echo "词库已下载到 /tmp/sensitive-lexicon"