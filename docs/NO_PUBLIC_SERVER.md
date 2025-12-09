# 无公网服务器的解决方案

## 问题说明

你的示例需要 3 个组件：

1. **信令服务器** - 需要公网访问（如果测试不同网络）
2. **STUN 服务器** - 已经用公网免费服务 ✅
3. **节点 A 和 B** - 不需要公网 IP ✅

## 解决方案对比

| 方案 | 难度 | 成本 | 适用场景 |
|------|------|------|---------|
| 本地测试 | ⭐ | 免费 | 学习原理 |
| 局域网测试 | ⭐⭐ | 免费 | 多设备测试 |
| 内网穿透 | ⭐⭐⭐ | 免费 | 真实 P2P 测试 |
| 公网服务器 | ⭐⭐⭐⭐ | 付费 | 生产环境 |

## 方案 1: 本地测试（最简单）✅

### 适用场景
- 学习 P2P 原理
- 验证代码逻辑
- 同一台电脑上测试

### 运行步骤

```bash
# 终端 1: 信令服务器
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
go run signaling_server.go

# 终端 2: 节点 A
go run peer.go A

# 终端 3: 节点 B
go run peer.go B A
```

### 预期结果
```
✅ 信令服务器：localhost:8080
✅ STUN 服务器：stun.l.google.com:19302（公网免费）
✅ P2P 连接：通过本地回环
✅ 成功率：100%
```

## 方案 2: 局域网测试 ✅

### 适用场景
- Mac + iPhone（同一 WiFi）
- Mac + 另一台电脑（同一 WiFi）
- 验证真实的 UDP 通信

### 步骤 1: 获取 Mac 的局域网 IP

```bash
# 查看 Mac 的 IP 地址
ifconfig | grep "inet " | grep -v 127.0.0.1
# 假设输出：inet 192.168.1.100
```

### 步骤 2: 修改 peer.go

```bash
# 编辑 peer.go，修改信令服务器地址
# 将 SIGNALING_SERVER = "http://localhost:8080"
# 改为 SIGNALING_SERVER = "http://192.168.1.100:8080"
```

或者创建一个新版本：

```bash
cat > peer_lan.go << 'GOEOF'
package main

import (
    "os"
    // ... 其他导入保持不变
)

const (
    SIGNALING_SERVER = "http://192.168.1.100:8080"  // 改成你的 Mac IP
    STUN_SERVER      = "stun.l.google.com:19302"
)

// ... 其余代码完全相同
GOEOF
```

### 步骤 3: 运行

```bash
# Mac 上运行信令服务器
go run signaling_server.go

# Mac 上运行节点 A
go run peer.go A

# iPhone/另一台电脑上运行节点 B
# 需要先安装 Go 环境，或者编译成可执行文件
go run peer.go B A
```

### 预期结果
```
✅ 信令服务器：192.168.1.100:8080
✅ STUN 服务器：stun.l.google.com:19302
✅ P2P 连接：通过局域网 IP
✅ 成功率：100%
```

## 方案 3: 使用内网穿透（真实 P2P 测试）⭐

### 适用场景
- Mac + 手机（手机用 4G/5G）
- 家里的电脑 + 公司的电脑
- 真实的 NAT 穿透测试

### 选择内网穿透工具

#### 选项 A: ngrok（推荐）

```bash
# 1. 安装 ngrok
brew install ngrok

# 2. 启动信令服务器
go run signaling_server.go

# 3. 在另一个终端启动 ngrok
ngrok http 8080

# 你会看到：
# Forwarding  https://xxxx-xx-xx-xx-xx.ngrok-free.app -> http://localhost:8080
```

#### 选项 B: Cloudflare Tunnel（免费，无限制）

```bash
# 1. 安装 cloudflared
brew install cloudflare/cloudflare/cloudflared

# 2. 启动信令服务器
go run signaling_server.go

# 3. 启动 tunnel
cloudflared tunnel --url http://localhost:8080

# 你会看到：
# Your quick Tunnel has been created! Visit it at:
# https://xxxx.trycloudflare.com
```

#### 选项 C: frp（开源，自己部署）

需要一台有公网 IP 的服务器，这里不适用。

### 修改代码使用公网地址

```bash
# 假设 ngrok 给你的地址是：https://abc123.ngrok-free.app

# 修改 peer.go
const (
    SIGNALING_SERVER = "https://abc123.ngrok-free.app"
    STUN_SERVER      = "stun.l.google.com:19302"
)
```

### 运行测试

```bash
# Mac 上
go run signaling_server.go  # 终端 1
ngrok http 8080             # 终端 2
go run peer.go A            # 终端 3

# 手机/另一台电脑上（不同网络）
go run peer.go B A
```

### 预期结果
```
✅ 信令服务器：https://abc123.ngrok-free.app（公网可访问）
✅ STUN 服务器：stun.l.google.com:19302
✅ P2P 连接：真实的 NAT 穿透！
✅ 成功率：60-80%（取决于 NAT 类型）
```

## 方案 4: 使用公共信令服务器（最简单的跨网络方案）

我可以帮你修改代码，使用一个简单的公共 WebSocket 服务器作为信令。

### 使用 WebSocket 公共服务

```bash
# 创建一个使用 WebSocket 的版本
# 可以使用 Pusher、Ably 等免费服务
```

## 快速决策指南

### 你的目标是什么？

#### 目标 1: 理解 P2P 原理
→ **方案 1: 本地测试** ✅
```bash
# 3 个终端，同一台电脑
# 5 分钟搞定
```

#### 目标 2: 验证真实通信
→ **方案 2: 局域网测试** ✅
```bash
# Mac + iPhone（同一 WiFi）
# 10 分钟搞定
```

#### 目标 3: 测试真实 NAT 穿透
→ **方案 3: 内网穿透** ⭐
```bash
# 使用 ngrok 或 Cloudflare Tunnel
# 15 分钟搞定
```

#### 目标 4: 生产环境部署
→ 需要购买云服务器
```bash
# 阿里云/腾讯云最便宜的服务器
# 约 ¥100/年
```

## 推荐方案

### 第 1 步: 本地测试（现在就可以做）

```bash
cd /Users/xiao/Data/workspace/GoProjects/p2p-video-demo/simple-demo
# 打开 3 个终端，按 QUICKSTART.md 运行
```

**目的：** 理解原理，验证代码

### 第 2 步: 局域网测试（如果有多个设备）

```bash
# 修改 peer.go 中的 SIGNALING_SERVER
# 在不同设备上运行
```

**目的：** 验证真实的 UDP 通信

### 第 3 步: 内网穿透测试（如果想测试真实 NAT 穿透）

```bash
# 安装 ngrok
brew install ngrok

# 启动 ngrok
ngrok http 8080

# 修改代码使用 ngrok 地址
```

**目的：** 体验真实的 P2P 打洞

## 常见问题

### Q: STUN 服务器需要自己搭建吗？
A: **不需要！** 代码中使用的 `stun.l.google.com:19302` 是 Google 提供的免费公共 STUN 服务器。

其他免费 STUN 服务器：
- `stun.l.google.com:19302`
- `stun1.l.google.com:19302`
- `stun2.l.google.com:19302`
- `stun.stunprotocol.org:3478`

### Q: 本地测试能看到 NAT 穿透效果吗？
A: **不能完全看到。** 本地测试时，两个节点在同一个 NAT 后面（或没有 NAT），看不到真实的穿透过程。但可以理解原理和验证代码逻辑。

### Q: 为什么需要信令服务器？
A: 信令服务器的作用是**交换地址信息**。A 和 B 都在 NAT 后面，不知道对方的公网地址，需要通过信令服务器告诉对方"我的公网地址是 xxx"。

### Q: 能用 EasyTier 的公共服务器吗？
A: EasyTier 的公共服务器（`tcp://public.easytier.cn:11010`）是 EasyTier 专用的协议，不能直接用于这个示例。但你可以参考 EasyTier 的思路。

## 总结

| 场景 | 需要公网服务器？ | 能测试吗？ | 推荐方案 |
|------|----------------|----------|---------|
| 同一台电脑 | ❌ 不需要 | ✅ 可以 | 直接运行 |
| 同一局域网 | ❌ 不需要 | ✅ 可以 | 修改 IP |
| 不同网络 | ✅ 需要 | ✅ 可以 | ngrok/Cloudflare |

**结论：** 即使没有公网服务器，你也可以：
1. ✅ 本地测试 - 理解原理
2. ✅ 局域网测试 - 验证通信
3. ✅ 使用内网穿透 - 测试真实 NAT 穿透

现在就可以开始测试了！🚀
