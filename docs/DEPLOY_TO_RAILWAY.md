# 🚀 部署信令服务器到 Railway.app（免费）

## 为什么选择 Railway.app？

- ✅ **完全免费** - 每月 $5 免费额度（足够小项目使用）
- ✅ **永久运行** - 不会休眠
- ✅ **自动 HTTPS** - 自动配置 SSL 证书
- ✅ **简单部署** - 一键部署
- ✅ **无需信用卡** - 注册即可使用

## 📋 部署步骤

### 步骤 1: 准备代码

在项目根目录创建 `Dockerfile`：

```dockerfile
FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o signaling cmd/signaling/main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/signaling .

# Railway 会自动设置 PORT 环境变量
CMD ["./signaling"]
```

### 步骤 2: 修改信令服务器支持环境变量端口

编辑 `cmd/signaling/main.go`，添加端口环境变量支持：

```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "os"
    "sync"
    "time"
)

// ... 其他代码保持不变 ...

func main() {
    // 从环境变量获取端口，默认 8080
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    http.HandleFunc("/register", registerHandler)
    http.HandleFunc("/get_peer", getPeerHandler)
    http.HandleFunc("/list_peers", listPeersHandler)

    addr := "0.0.0.0:" + port
    fmt.Printf("🚀 信令服务器启动在 http://%s\n", addr)
    fmt.Println("📋 API:")
    fmt.Println("   POST /register       - 注册节点")
    fmt.Println("   GET  /get_peer?id=X  - 获取节点信息")
    fmt.Println("   GET  /list_peers     - 列出所有节点")
    fmt.Println()

    if err := http.ListenAndServe(addr, nil); err != nil {
        panic(err)
    }
}
```

### 步骤 3: 推送到 GitHub

```bash
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo

# 初始化 Git（如果还没有）
git init

# 添加 .gitignore
cat > .gitignore << 'GITIGNORE'
bin/
*.exe
.DS_Store
GITIGNORE

# 提交代码
git add .
git commit -m "Initial commit: P2P hole punching demo"

# 创建 GitHub 仓库并推送
# 访问 https://github.com/new 创建仓库
git remote add origin https://github.com/YOUR_USERNAME/p2p-demo.git
git branch -M main
git push -u origin main
```

### 步骤 4: 部署到 Railway

1. **访问 Railway.app**
   - 打开 https://railway.app/
   - 点击 "Start a New Project"
   - 使用 GitHub 账号登录

2. **选择仓库**
   - 点击 "Deploy from GitHub repo"
   - 选择你刚才创建的仓库
   - 点击 "Deploy Now"

3. **等待部署**
   - Railway 会自动检测 Dockerfile
   - 自动构建和部署
   - 大约 2-3 分钟完成

4. **获取公网地址**
   - 部署完成后，点击项目
   - 点击 "Settings" → "Networking"
   - 点击 "Generate Domain"
   - 你会得到一个地址，比如：`https://p2p-demo-production.up.railway.app`

### 步骤 5: 使用你的信令服务器

修改 `cmd/peer/main.go`：

```go
const (
    SIGNALING_SERVER = "https://p2p-demo-production.up.railway.app"
    STUN_SERVER      = "stun.l.google.com:19302"
)
```

### 步骤 6: 测试

```bash
# 在任何网络环境下运行
go run cmd/peer/main.go A
go run cmd/peer/main.go B A
```

## 🎉 完成！

现在你有了一个：
- ✅ 永久运行的信令服务器
- ✅ 自动 HTTPS
- ✅ 全球可访问
- ✅ 完全免费

## 📊 Railway 免费额度

- **每月 $5 免费额度**
- **500 小时运行时间**
- **100GB 出站流量**
- **8GB 内存**
- **8 vCPU**

对于学习和小项目完全够用！

## 🔄 更新部署

每次推送到 GitHub，Railway 会自动重新部署：

```bash
git add .
git commit -m "Update signaling server"
git push
```

## 🌟 其他免费部署平台

如果 Railway 不满足需求，还可以试试：

### Render.com
- 完全免费
- 15 分钟无活动会休眠
- 部署方式类似

### Fly.io
- 免费额度充足
- 不会休眠
- 需要信用卡验证（不扣费）

### Vercel（不推荐用于信令服务器）
- 适合静态网站和 Serverless
- 不适合长连接服务

## 💡 提示

1. **监控使用情况**
   - 在 Railway Dashboard 查看使用量
   - 避免超出免费额度

2. **优化性能**
   - 定期清理过期节点
   - 添加日志记录
   - 设置合理的超时时间

3. **安全性**
   - 添加 API 限流
   - 验证请求来源
   - 定期更新依赖
