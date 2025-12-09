#!/bin/bash

echo "🧪 测试 P2P 打洞示例"
echo "===================="
echo ""

# 检查文件是否存在
echo "📁 检查文件..."
if [ ! -f "cmd/signaling/main.go" ]; then
    echo "❌ cmd/signaling/main.go 不存在"
    exit 1
fi

if [ ! -f "cmd/peer/main.go" ]; then
    echo "❌ cmd/peer/main.go 不存在"
    exit 1
fi

echo "✅ 所有必需文件都存在"
echo ""

# 检查代码中的关键修复
echo "🔍 检查代码修复..."
if grep -q "strings.Contains(message, \"ping\")" cmd/peer/main.go; then
    echo "✅ peer 包含正确的消息匹配逻辑"
else
    echo "❌ peer 缺少正确的消息匹配逻辑"
    exit 1
fi

echo ""

# 检查是否可以编译
echo "🔨 检查编译..."
if go build -o /tmp/test_signaling cmd/signaling/main.go 2>/dev/null; then
    echo "✅ signaling 编译成功"
    rm -f /tmp/test_signaling
else
    echo "❌ signaling 编译失败"
    exit 1
fi

if go build -o /tmp/test_peer cmd/peer/main.go 2>/dev/null; then
    echo "✅ peer 编译成功"
    rm -f /tmp/test_peer
else
    echo "❌ peer 编译失败"
    exit 1
fi

echo ""
echo "🎉 所有检查通过！"
echo ""
echo "现在可以运行："
echo "  make run-signaling  # 终端 1"
echo "  make run-peer-a     # 终端 2"
echo "  make run-peer-b     # 终端 3"
echo ""
echo "或者："
echo "  go run cmd/signaling/main.go  # 终端 1"
echo "  go run cmd/peer/main.go A     # 终端 2"
echo "  go run cmd/peer/main.go B A   # 终端 3"
