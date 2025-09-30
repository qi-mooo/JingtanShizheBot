#!/bin/bash

echo "==================================="
echo "  静坛使者 Bot 快速设置脚本"
echo "==================================="
echo ""

# 检查是否已有配置文件
if [ -f "config.yaml" ]; then
    echo "⚠️  检测到已存在 config.yaml 文件"
    read -p "是否要覆盖？(y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "跳过配置文件创建"
    else
        cp config.example.yaml config.yaml
        echo "✓ 已创建 config.yaml"
    fi
else
    cp config.example.yaml config.yaml
    echo "✓ 已创建 config.yaml"
fi

echo ""
echo "请编辑 config.yaml 文件，填入以下信息："
echo "  1. Telegram Bot Token (从 @BotFather 获取)"
echo "  2. Gemini API Key (从 Google AI Studio 获取，可选)"
echo ""

read -p "是否现在打开配置文件进行编辑？(y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    if command -v vim &> /dev/null; then
        vim config.yaml
    elif command -v nano &> /dev/null; then
        nano config.yaml
    elif command -v vi &> /dev/null; then
        vi config.yaml
    else
        echo "未找到文本编辑器，请手动编辑 config.yaml"
    fi
fi

echo ""
read -p "是否下载推荐的敏感词库？(y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    echo "正在下载 Sensitive-lexicon 敏感词库..."
    
    # 克隆敏感词库到临时目录
    if git clone --depth=1 https://github.com/konsheng/Sensitive-lexicon.git /tmp/sensitive-lexicon 2>/dev/null; then
        echo "✓ 词库下载成功"
        
        # 创建 rules 目录
        mkdir -p rules
        
        # 询问要导入哪些分类
        echo ""
        echo "可用的词库分类："
        echo "  1) 政治敏感 (politics.txt)"
        echo "  2) 色情相关 (porn.txt)"
        echo "  3) 暴力相关 (violence.txt)"
        echo "  4) 全部导入"
        echo "  5) 跳过"
        echo ""
        read -p "请选择 (1-5): " choice
        
        case $choice in
            1)
                if [ -f "/tmp/sensitive-lexicon/Organized/politics.txt" ]; then
                    cp /tmp/sensitive-lexicon/Organized/politics.txt rules/politics.txt
                    echo "✓ 已导入政治敏感词库"
                fi
                ;;
            2)
                if [ -f "/tmp/sensitive-lexicon/Organized/porn.txt" ]; then
                    cp /tmp/sensitive-lexicon/Organized/porn.txt rules/porn.txt
                    echo "✓ 已导入色情相关词库"
                fi
                ;;
            3)
                if [ -f "/tmp/sensitive-lexicon/Organized/violence.txt" ]; then
                    cp /tmp/sensitive-lexicon/Organized/violence.txt rules/violence.txt
                    echo "✓ 已导入暴力相关词库"
                fi
                ;;
            4)
                if [ -d "/tmp/sensitive-lexicon/Organized" ]; then
                    cp /tmp/sensitive-lexicon/Organized/*.txt rules/ 2>/dev/null
                    echo "✓ 已导入所有分类词库"
                fi
                ;;
            *)
                echo "跳过词库导入"
                ;;
        esac
        
        # 清理临时文件
        rm -rf /tmp/sensitive-lexicon
    else
        echo "⚠ 词库下载失败，请手动下载："
        echo "   git clone https://github.com/konsheng/Sensitive-lexicon.git"
    fi
fi

echo ""
echo "正在安装依赖..."
go mod tidy
echo "✓ 依赖安装完成"

echo ""
echo "正在编译..."
go build -o JingtanShizheBot main.go
echo "✓ 编译完成"

echo ""
echo "==================================="
echo "  设置完成！"
echo "==================================="
echo ""
echo "下一步："
echo "  1. 确保已正确配置 config.yaml"
echo "  2. 在 rules/ 目录添加或修改关键词规则"
echo "  3. 运行 ./JingtanShizheBot 启动 Bot"
echo ""
echo "详细使用说明请查看 README.md 和 USAGE.md"
echo ""
