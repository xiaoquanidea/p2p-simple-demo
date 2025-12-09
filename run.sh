#!/bin/bash

echo "🚀 P2P 打洞示例 - 快速启动"
echo "======================================"
echo ""
echo "请选择运行方式："
echo ""
echo "  1) 本地测试（3 个终端）"
echo "  2) 使用 Cloudflare Tunnel"
echo "  3) 编译可执行文件"
echo "  4) 查看帮助"
echo ""
read -p "请选择 [1-4]: " choice

case $choice in
  1)
    echo ""
    echo "📋 本地测试模式"
    echo "======================================"
    echo ""
    echo "请在 3 个终端分别运行以下命令："
    echo ""
    echo "  终端 1: make run-signaling"
    echo "  终端 2: make run-peer-a"
    echo "  终端 3: make run-peer-b"
    echo ""
    echo "或者使用 go run："
    echo ""
    echo "  终端 1: go run cmd/signaling/main.go"
    echo "  终端 2: go run cmd/peer/main.go A"
    echo "  终端 3: go run cmd/peer/main.go B A"
    echo ""
    ;;
  2)
    echo ""
    echo "🌐 Cloudflare Tunnel 模式"
    echo "======================================"
    echo ""
    if ! command -v cloudflared &> /dev/null; then
      echo "❌ cloudflared 未安装"
      echo ""
      echo "请先安装："
      echo "  brew install cloudflare/cloudflare/cloudflared"
      echo ""
      exit 1
    fi
    ./scripts/start_with_cloudflare.sh
    ;;
  3)
    echo ""
    echo "🔨 编译模式"
    echo "======================================"
    echo ""
    make build
    ;;
  4)
    echo ""
    make help
    echo ""
    echo "📚 更多文档："
    echo "  README.md                        - 项目主文档"
    echo "  docs/QUICKSTART.md               - 快速开始"
    echo "  docs/PRINCIPLE.md                - 原理详解"
    echo "  docs/FREE_SIGNALING_SERVERS.md   - 免费信令服务器"
    echo ""
    ;;
  *)
    echo ""
    echo "❌ 无效选择"
    exit 1
    ;;
esac
