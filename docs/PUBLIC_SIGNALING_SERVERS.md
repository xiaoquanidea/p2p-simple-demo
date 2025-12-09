# 🌐 公网免费信令服务器方案

## 🎯 直接可用的公共服务器

### ❌ 坏消息
目前**没有**专门为 UDP 打洞提供的免费公共信令服务器。

### ✅ 好消息
有多种**免费部署**方案，10 分钟就能拥有自己的公网信令服务器！

## 📊 方案对比

| 方案 | 部署时间 | 稳定性 | 是否休眠 | 需要信用卡 | 推荐度 |
|------|---------|--------|---------|-----------|--------|
| **Railway.app** | 5 分钟 | ⭐⭐⭐⭐⭐ | ❌ 不休眠 | ❌ 不需要 | ⭐⭐⭐⭐⭐ |
| **Render.com** | 5 分钟 | ⭐⭐⭐⭐ | ✅ 15分钟休眠 | ❌ 不需要 | ⭐⭐⭐⭐ |
| **Fly.io** | 10 分钟 | ⭐⭐⭐⭐⭐ | ❌ 不休眠 | ✅ 需要 | ⭐⭐⭐⭐ |
| **Cloudflare Tunnel** | 1 分钟 | ⭐⭐⭐⭐⭐ | ❌ 不休眠 | ❌ 不需要 | ⭐⭐⭐⭐⭐ |

## 🚀 最快方案：Cloudflare Tunnel（1 分钟）

### 优点
- ✅ **最快** - 1 分钟搞定
- ✅ **完全免费** - 无限制
- ✅ **不休眠** - 只要你的电脑开着
- ✅ **无需注册** - 直接使用

### 缺点
- ❌ 需要保持电脑运行
- ❌ URL 每次启动会变化

### 使用方法

```bash
# 1. 安装
brew install cloudflare/cloudflare/cloudflared

# 2. 启动信令服务器
make run-signaling &

# 3. 启动 Tunnel
cloudflared tunnel --url http://localhost:8080
```

你会得到：`https://random-name.trycloudflare.com`

## 🏆 最推荐方案：Railway.app（5 分钟）

### 为什么选择 Railway？

- ✅ **完全免费** - 每月 $5 免费额度
- ✅ **永久运行** - 不会休眠
- ✅ **自动 HTTPS** - 自动配置 SSL
- ✅ **一键部署** - 连接 GitHub 即可
- ✅ **无需信用卡** - 注册即用

### 快速部署（5 分钟）

#### 步骤 1: 准备文件

项目已经包含了所需的 `Dockerfile`，无需额外配置！

#### 步骤 2: 推送到 GitHub

```bash
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo

# 初始化 Git
git init
git add .
git commit -m "P2P hole punching demo"

# 创建 GitHub 仓库
# 访问 https://github.com/new

# 推送代码
git remote add origin https://github.com/YOUR_USERNAME/p2p-demo.git
git branch -M main
git push -u origin main
```

#### 步骤 3: 部署到 Railway

1. 访问 https://railway.app/
2. 点击 "Start a New Project"
3. 选择 "Deploy from GitHub repo"
4. 选择你的仓库
5. 等待 2-3 分钟部署完成

#### 步骤 4: 获取公网地址

1. 点击项目 → Settings → Networking
2. 点击 "Generate Domain"
3. 得到地址：`https://your-app.up.railway.app`

#### 步骤 5: 使用

修改 `cmd/peer/main.go`：

```go
const SIGNALING_SERVER = "https://your-app.up.railway.app"
```

然后在任何网络环境运行：

```bash
go run cmd/peer/main.go A
go run cmd/peer/main.go B A
```

### Railway 免费额度

- 每月 $5 免费额度
- 500 小时运行时间
- 100GB 出站流量
- 对于学习和小项目完全够用！

## 🌟 其他方案

### 2️⃣ Render.com（完全免费，但会休眠）

**优点：**
- ✅ 完全免费
- ✅ 自动 HTTPS
- ✅ 简单部署

**缺点：**
- ❌ 15 分钟无活动会休眠
- ❌ 冷启动需要 30-60 秒

**部署步骤：**

1. 访问 https://render.com/
2. 注册账号
3. 点击 "New +" → "Web Service"
4. 连接 GitHub 仓库
5. 配置：
   - Build Command: `go build -o signaling cmd/signaling/main.go`
   - Start Command: `./signaling`
6. 点击 "Create Web Service"

你会得到：`https://your-app.onrender.com`

### 3️⃣ Fly.io（需要信用卡，但不扣费）

**优点：**
- ✅ 免费额度充足
- ✅ 全球部署
- ✅ 不会休眠
- ✅ 性能好

**缺点：**
- ❌ 需要信用卡验证（不扣费）

**部署步骤：**

```bash
# 1. 安装 flyctl
brew install flyctl

# 2. 登录
flyctl auth login

# 3. 初始化
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
flyctl launch

# 4. 部署
flyctl deploy
```

你会得到：`https://your-app.fly.dev`

## 📝 快速决策指南

### 场景 1: 临时测试（今天用）
→ **Cloudflare Tunnel** ⭐⭐⭐⭐⭐
```bash
cloudflared tunnel --url http://localhost:8080
```

### 场景 2: 学习项目（几周）
→ **Railway.app** ⭐⭐⭐⭐⭐
- 一次部署，长期使用
- 不会休眠
- 完全免费

### 场景 3: 个人项目（几个月）
→ **Railway.app** 或 **Fly.io** ⭐⭐⭐⭐⭐
- 稳定可靠
- 性能好
- 免费额度充足

### 场景 4: 生产环境
→ 自己的云服务器
- 阿里云/腾讯云（约 ¥100/年）
- 完全可控

## 🎯 我的推荐

### 最快开始（现在就用）
```bash
# 1 分钟搞定
brew install cloudflare/cloudflare/cloudflared
make run-signaling &
cloudflared tunnel --url http://localhost:8080
```

### 长期使用（10 分钟搞定）
1. 推送代码到 GitHub
2. 部署到 Railway.app
3. 获得永久 URL
4. 完成！

## 💡 提示

### 如果使用 Railway/Render/Fly.io

1. **第一次部署后**，你会得到一个永久 URL
2. **修改 `cmd/peer/main.go`**，将 `SIGNALING_SERVER` 改为你的 URL
3. **提交并推送**，服务会自动更新
4. **在任何网络环境**都可以使用

### 如果使用 Cloudflare Tunnel

1. **每次启动** URL 都会变化
2. **需要修改代码**中的 `SIGNALING_SERVER`
3. **适合临时测试**，不适合长期使用

## 🔗 相关链接

- [Railway.app](https://railway.app/)
- [Render.com](https://render.com/)
- [Fly.io](https://fly.io/)
- [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/connections/connect-apps/)

## 📚 详细教程

详见 [DEPLOY_TO_RAILWAY.md](DEPLOY_TO_RAILWAY.md)

---

**🎉 现在你有多种免费方案可以选择！**
