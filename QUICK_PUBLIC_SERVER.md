# 🚀 3 分钟获得公网信令服务器

## 方案 1: 使用 ngrok（最简单）⭐⭐⭐⭐⭐

### 步骤 1: 安装 ngrok

```bash
# macOS
brew install ngrok

# 或者直接下载
# 访问 https://ngrok.com/download
```

### 步骤 2: 启动信令服务器

```bash
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
make run-signaling
```

### 步骤 3: 启动 ngrok（新终端）

```bash
ngrok http 8080
```

你会看到：

```
Session Status                online
Account                       Free (Limited)
Forwarding                    https://abc123.ngrok-free.app -> http://localhost:8080
```

### 步骤 4: 复制公网地址

复制 `https://abc123.ngrok-free.app`

### 步骤 5: 修改 peer 代码

编辑 `cmd/peer/main.go`，找到：

```go
const SIGNALING_SERVER = "http://localhost:8080"
```

改为：

```go
const SIGNALING_SERVER = "https://abc123.ngrok-free.app"
```

### 步骤 6: 在不同网络测试

**电脑 A（比如家里）：**
```bash
go run cmd/peer/main.go A
```

**电脑 B（比如公司/4G 热点）：**
```bash
go run cmd/peer/main.go B A
```

### ✅ 完成！

现在两台不同网络的电脑可以 P2P 连接了！

---

## 方案 2: 使用 Cloudflare Tunnel（完全免费）⭐⭐⭐⭐⭐

### 步骤 1: 安装 cloudflared

```bash
# macOS
brew install cloudflare/cloudflare/cloudflared

# Linux
wget https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64
chmod +x cloudflared-linux-amd64
sudo mv cloudflared-linux-amd64 /usr/local/bin/cloudflared
```

### 步骤 2: 启动信令服务器

```bash
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
make run-signaling
```

### 步骤 3: 启动 Cloudflare Tunnel（新终端）

```bash
cloudflared tunnel --url http://localhost:8080
```

你会看到：

```
Your quick Tunnel has been created! Visit it at:
https://random-name-1234.trycloudflare.com
```

### 步骤 4: 使用公网地址

复制 `https://random-name-1234.trycloudflare.com`，然后修改 `cmd/peer/main.go`

### ✅ 优点

- ✅ 完全免费
- ✅ 无需注册
- ✅ 无限制
- ✅ 稳定

### ⚠️ 注意

- 每次重启 URL 会变化
- 需要保持终端运行

---

## 方案 3: 使用我提供的临时服务器

**如果你不想自己搭建**，我可以帮你快速部署一个到 Railway.app，然后给你一个永久 URL。

但这需要：
1. 你有 GitHub 账号
2. 我帮你部署（5 分钟）
3. 你会得到一个永久 URL，比如：`https://p2p-signaling.up.railway.app`

---

## 🎯 我的推荐

### 如果只测试 2 天
→ **使用 ngrok** 或 **Cloudflare Tunnel**
- 3 分钟搞定
- 完全免费
- 无需注册

### 如果长期使用
→ **部署到 Railway.app**
- 一次部署，永久使用
- 完全免费
- 不会休眠

---

## 📝 快速命令

### ngrok 方式（推荐）

```bash
# 终端 1: 启动信令服务器
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
make run-signaling

# 终端 2: 启动 ngrok
brew install ngrok  # 如果没安装
ngrok http 8080

# 复制 https://xxx.ngrok-free.app
# 修改 cmd/peer/main.go 中的 SIGNALING_SERVER
# 然后在不同网络运行 peer
```

### Cloudflare Tunnel 方式

```bash
# 终端 1: 启动信令服务器
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
make run-signaling

# 终端 2: 启动 Tunnel
brew install cloudflare/cloudflare/cloudflared  # 如果没安装
cloudflared tunnel --url http://localhost:8080

# 复制 https://xxx.trycloudflare.com
# 修改 cmd/peer/main.go 中的 SIGNALING_SERVER
# 然后在不同网络运行 peer
```

---

## ❓ 常见问题

### Q: ngrok 免费版有限制吗？
A: 有，但对测试够用：
- 每分钟 40 个连接
- 每次启动 URL 会变
- 需要注册（免费）

### Q: Cloudflare Tunnel 有限制吗？
A: 几乎没有：
- 完全免费
- 无连接限制
- 无需注册
- 每次启动 URL 会变

### Q: 哪个更稳定？
A: Cloudflare Tunnel 更稳定，但 ngrok 更简单

### Q: 我能用别人的信令服务器吗？
A: 理论上可以，但：
- 没有公开的免费服务器
- 不建议用不可信的服务器
- 自己搭建最安全

---

## 🎉 总结

**最快方案（3 分钟）：**
```bash
brew install ngrok
make run-signaling &
ngrok http 8080
# 复制 URL，修改代码，测试！
```

需要我帮你部署一个永久的吗？
