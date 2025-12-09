#!/bin/bash

# 检查 cloudflared 是否安装
if ! command -v cloudflared &> /dev/null; then
    echo "❌ cloudflared 未安装"
    echo ""
    echo "请先安装 cloudflared:"
    echo "  macOS:   brew install cloudflare/cloudflare/cloudflared"
    echo "  Linux:   wget https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64"
    echo ""
    exit 1
fi

echo "🚀 启动 P2P 打洞示例（使用 Cloudflare Tunnel）"
echo "================================================"
echo ""

# 启动信令服务器
echo "📡 启动信令服务器..."
go run cmd/signaling/main.go &
SERVER_PID=$!
sleep 2

# 启动 Cloudflare Tunnel
echo ""
echo "🌐 启动 Cloudflare Tunnel..."
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
cloudflared tunnel --url http://localhost:8080 &
TUNNEL_PID=$!

sleep 3

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "✅ 服务已启动！"
echo ""
echo "📋 下一步："
echo "  1. 复制上面的 trycloudflare.com 地址"
echo "  2. 修改 cmd/peer/main.go 中的 SIGNALING_SERVER 常量"
echo "  3. 在不同网络环境下运行："
echo "     go run cmd/peer/main.go A"
echo "     go run cmd/peer/main.go B A"
echo ""
echo "按 Ctrl+C 停止所有服务"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

# 捕获退出信号
trap "echo ''; echo '🛑 停止服务...'; kill $SERVER_PID $TUNNEL_PID 2>/dev/null; exit 0" INT TERM

# 等待
wait
