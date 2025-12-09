# 免费信令服务器方案

## 🎯 方案对比

| 方案 | 难度 | 稳定性 | 延迟 | 推荐度 |
|------|------|--------|------|--------|
| 本地服务器 | ⭐ | ⭐⭐⭐⭐⭐ | 最低 | ⭐⭐⭐⭐⭐ |
| Cloudflare Tunnel | ⭐⭐ | ⭐⭐⭐⭐⭐ | 低 | ⭐⭐⭐⭐⭐ |
| ngrok | ⭐⭐ | ⭐⭐⭐⭐ | 低 | ⭐⭐⭐⭐ |
| PieSocket | ⭐⭐⭐ | ⭐⭐⭐ | 中 | ⭐⭐⭐ |
| Pusher | ⭐⭐⭐ | ⭐⭐⭐⭐ | 中 | ⭐⭐⭐ |
| Railway.app | ⭐⭐⭐ | ⭐⭐⭐⭐ | 低 | ⭐⭐⭐⭐ |

## 1️⃣ 本地服务器（推荐用于学习）

### 优点
- ✅ 完全免费
- ✅ 无限制
- ✅ 延迟最低
- ✅ 完全可控

### 缺点
- ❌ 只能同一网络测试（或需要内网穿透）

### 使用方法
```bash
# 直接运行
go run signaling_server.go
```

## 2️⃣ Cloudflare Tunnel（强烈推荐）⭐⭐⭐⭐⭐

### 优点
- ✅ 完全免费
- ✅ 无限制
- ✅ 稳定性极高
- ✅ 全球 CDN 加速
- ✅ 自动 HTTPS

### 缺点
- ❌ 需要安装客户端

### 使用方法

#### 步骤 1: 安装 cloudflared
```bash
# macOS
brew install cloudflare/cloudflare/cloudflared

# Linux
wget https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64
chmod +x cloudflared-linux-amd64
sudo mv cloudflared-linux-amd64 /usr/local/bin/cloudflared

# Windows
# 下载: https://github.com/cloudflare/cloudflared/releases
```

#### 步骤 2: 启动信令服务器
```bash
# 终端 1
go run signaling_server.go
```

#### 步骤 3: 启动 Cloudflare Tunnel
```bash
# 终端 2
cloudflared tunnel --url http://localhost:8080
```

你会看到：
```
Your quick Tunnel has been created! Visit it at:
https://random-name-1234.trycloudflare.com
```

#### 步骤 4: 修改 peer.go 使用公网地址
```go
const (
    SIGNALING_SERVER = "https://random-name-1234.trycloudflare.com"
    STUN_SERVER      = "stun.l.google.com:19302"
)
```

#### 步骤 5: 运行节点
```bash
# 在任何网络环境下运行
go run peer.go A
go run peer.go B A
```

### 一键启动脚本
```bash
#!/bin/bash
# start_with_cloudflare.sh

echo "🚀 启动信令服务器..."
go run signaling_server.go &
SERVER_PID=$!

sleep 2

echo "🌐 启动 Cloudflare Tunnel..."
cloudflared tunnel --url http://localhost:8080 &
TUNNEL_PID=$!

echo ""
echo "✅ 服务已启动！"
echo "📋 请复制上面的 trycloudflare.com 地址"
echo "📝 修改 peer.go 中的 SIGNALING_SERVER 为该地址"
echo ""
echo "按 Ctrl+C 停止所有服务"

trap "kill $SERVER_PID $TUNNEL_PID" EXIT
wait
```

## 3️⃣ ngrok（简单易用）⭐⭐⭐⭐

### 优点
- ✅ 简单易用
- ✅ 稳定
- ✅ 有 Web UI

### 缺点
- ❌ 免费版有连接数限制
- ❌ 免费版 URL 会变化

### 使用方法

#### 步骤 1: 安装 ngrok
```bash
# macOS
brew install ngrok

# 或访问 https://ngrok.com/download
```

#### 步骤 2: 注册账号（可选，但推荐）
```bash
# 访问 https://dashboard.ngrok.com/signup
# 获取 authtoken
ngrok config add-authtoken YOUR_AUTH_TOKEN
```

#### 步骤 3: 启动
```bash
# 终端 1
go run signaling_server.go

# 终端 2
ngrok http 8080
```

你会看到：
```
Forwarding  https://xxxx-xx-xx-xx.ngrok-free.app -> http://localhost:8080
```

## 4️⃣ PieSocket（免费 WebSocket 服务）⭐⭐⭐

### 优点
- ✅ 专门的 WebSocket 服务
- ✅ 免费额度充足
- ✅ 无需安装

### 缺点
- ❌ 需要注册
- ❌ 需要修改代码

### 使用方法

#### 步骤 1: 注册账号
访问 https://www.piesocket.com/
免费额度：
- 100 并发连接
- 无限消息

#### 步骤 2: 获取 API Key
登录后在 Dashboard 获取 API Key

#### 步骤 3: 使用 WebSocket 版本
```bash
# 使用我提供的 peer_websocket.go
go run peer_websocket.go --api-key YOUR_API_KEY A
```

## 5️⃣ Railway.app（免费部署）⭐⭐⭐⭐

### 优点
- ✅ 永久运行
- ✅ 自动 HTTPS
- ✅ 简单部署

### 缺点
- ❌ 需要 GitHub 账号
- ❌ 免费额度有限（每月 $5）

### 使用方法

#### 步骤 1: 准备代码
```bash
# 创建 Dockerfile
cat > Dockerfile << 'DOCKER'
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o signaling signaling_server.go
EXPOSE 8080
CMD ["./signaling"]
DOCKER
```

#### 步骤 2: 推送到 GitHub
```bash
git init
git add .
git commit -m "Initial commit"
git remote add origin YOUR_GITHUB_REPO
git push -u origin main
```

#### 步骤 3: 部署到 Railway
1. 访问 https://railway.app/
2. 点击 "Start a New Project"
3. 选择 "Deploy from GitHub repo"
4. 选择你的仓库
5. 等待部署完成

你会得到一个永久的 URL：`https://your-app.railway.app`

## 6️⃣ Render.com（免费部署）⭐⭐⭐⭐

### 优点
- ✅ 完全免费
- ✅ 自动 HTTPS
- ✅ 简单部署

### 缺点
- ❌ 15 分钟无活动会休眠
- ❌ 冷启动较慢

### 使用方法

#### 步骤 1: 访问 https://render.com/
注册账号

#### 步骤 2: 创建 Web Service
1. 点击 "New +"
2. 选择 "Web Service"
3. 连接 GitHub 仓库
4. 配置：
   - Build Command: `go build -o signaling signaling_server.go`
   - Start Command: `./signaling`
   - Port: `8080`

#### 步骤 3: 部署
等待部署完成，你会得到：`https://your-app.onrender.com`

## 7️⃣ Fly.io（免费部署）⭐⭐⭐⭐

### 优点
- ✅ 免费额度充足
- ✅ 全球部署
- ✅ 不会休眠

### 缺点
- ❌ 需要信用卡验证（不扣费）

### 使用方法

#### 步骤 1: 安装 flyctl
```bash
# macOS
brew install flyctl

# Linux
curl -L https://fly.io/install.sh | sh
```

#### 步骤 2: 登录
```bash
flyctl auth login
```

#### 步骤 3: 部署
```bash
# 初始化
flyctl launch

# 部署
flyctl deploy
```

## 🎯 推荐方案

### 场景 1: 本地学习测试
→ **本地服务器** ⭐⭐⭐⭐⭐
```bash
go run signaling_server.go
```

### 场景 2: 跨网络测试（临时）
→ **Cloudflare Tunnel** ⭐⭐⭐⭐⭐
```bash
cloudflared tunnel --url http://localhost:8080
```

### 场景 3: 跨网络测试（长期）
→ **Railway.app** 或 **Fly.io** ⭐⭐⭐⭐
- 一次部署，永久使用
- 自动 HTTPS
- 稳定可靠

### 场景 4: 生产环境
→ 自己的云服务器
- 阿里云/腾讯云最便宜的服务器（约 ¥100/年）
- 完全可控

## 📝 快速开始

### 最简单的方案（推荐）

```bash
# 1. 安装 Cloudflare Tunnel
brew install cloudflare/cloudflare/cloudflared

# 2. 启动信令服务器
go run signaling_server.go &

# 3. 启动 Tunnel
cloudflared tunnel --url http://localhost:8080
```

复制输出的 URL，修改 `peer.go`：
```go
const SIGNALING_SERVER = "https://your-url.trycloudflare.com"
```

然后在任何网络环境下运行：
```bash
go run peer.go A
go run peer.go B A
```

🎉 完成！
