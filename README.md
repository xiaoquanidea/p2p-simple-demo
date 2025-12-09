# 🚀 P2P UDP 打洞示例项目

一个简单易懂的 P2P UDP 打洞（Hole Punching）示例项目，帮助你理解 NAT 穿透的核心原理。

## 📖 项目简介

这个项目展示了如何在没有公网 IP 的情况下，通过 UDP 打洞技术实现两个节点的直接通信。这是 **WebRTC、EasyTier、ZeroTier** 等 P2P 技术的核心原理。

### ✨ 特性

- ✅ 完整的 P2P 打洞实现
- ✅ 使用免费的 STUN 服务器
- ✅ 支持多种信令服务器方案
- ✅ 清晰的日志输出
- ✅ 详细的文档和注释
- ✅ 开箱即用的脚本

## 📁 项目结构

```
simple-demo/
├── README.md                 # 📖 项目主文档
├── go.mod                    # Go 模块定义
├── config.yaml               # ⚙️ 配置文件
├── Makefile                  # 🔨 构建脚本
├── run.sh                    # 🚀 交互式启动脚本
├── test.sh                   # 🧪 测试脚本
│
├── cmd/                      # 命令行程序
│   ├── signaling/            # 信令服务器
│   │   └── main.go
│   └── peer/                 # 节点程序
│       └── main.go
│
├── scripts/                  # 实用脚本
│   └── start_with_cloudflare.sh
│
├── docs/                     # 文档
│   ├── QUICKSTART.md         # 快速开始
│   ├── PRINCIPLE.md          # 原理详解
│   ├── FREE_SIGNALING_SERVERS.md  # 免费信令服务器
│   └── CHANGELOG.md          # 更新日志
│
└── bin/                      # 编译输出（make build）
    ├── signaling
    └── peer
```

## 🚀 快速开始

### 前置要求

- Go 1.21+
- 网络连接（访问 STUN 服务器）

### 方法 1: 使用 Makefile（推荐）

```bash
# 安装依赖
make install

# 打开 3 个终端

# 终端 1: 启动信令服务器
make run-signaling

# 终端 2: 启动节点 A
make run-peer-a

# 终端 3: 启动节点 B（连接到 A）
make run-peer-b
```

### 方法 2: 使用 go run

```bash
# 终端 1: 启动信令服务器
go run cmd/signaling/main.go

# 终端 2: 启动节点 A
go run cmd/peer/main.go A

# 终端 3: 启动节点 B（连接到 A）
go run cmd/peer/main.go B A
```

### 方法 3: 编译后运行

```bash
# 编译
make build

# 运行
./bin/signaling  # 终端 1
./bin/peer A     # 终端 2
./bin/peer B A   # 终端 3
```

### 预期输出

**节点 A:**
```
🎉 P2P 连接建立！对端: 141.11.146.69:61949
[18:32:03] 📨 收到消息: ping from B
[18:32:03] 📤 已回复: pong from A
```

**节点 B:**
```
🎉 P2P 连接建立！对端: 141.11.146.69:60847
[18:32:03] 📨 收到消息: pong from A
```

## 🌐 跨网络测试

如果你想测试真实的 NAT 穿透（比如手机 4G 连接家里电脑）：

### 使用 Cloudflare Tunnel（推荐）

```bash
# 1. 安装 Cloudflare Tunnel
brew install cloudflare/cloudflare/cloudflared

# 2. 使用脚本启动
./scripts/start_with_cloudflare.sh

# 3. 复制输出的 trycloudflare.com 地址

# 4. 修改 cmd/peer/main.go 中的 SIGNALING_SERVER
const SIGNALING_SERVER = "https://your-url.trycloudflare.com"

# 5. 在不同网络环境下运行
go run cmd/peer/main.go A
go run cmd/peer/main.go B A
```

详见 [docs/FREE_SIGNALING_SERVERS.md](docs/FREE_SIGNALING_SERVERS.md)

## 🛠️ 常用命令

```bash
make help           # 查看所有命令
make install        # 安装依赖
make test           # 运行测试
make build          # 编译可执行文件
make clean          # 清理编译文件
make run-signaling  # 运行信令服务器
make run-peer-a     # 运行节点 A
make run-peer-b     # 运行节点 B
```

## 📚 文档

- **[快速开始](docs/QUICKSTART.md)** - 5 分钟上手指南
- **[原理详解](docs/PRINCIPLE.md)** - 深入理解 P2P 打洞
- **[免费信令服务器](docs/FREE_SIGNALING_SERVERS.md)** - 7 种免费方案对比
- **[更新日志](docs/CHANGELOG.md)** - 版本历史

## 🎓 核心原理

### 1. STUN 查询公网地址
```
节点 A → STUN 服务器 → 得知公网地址 141.11.146.69:60847
```

### 2. 信令服务器交换地址
```
节点 A → 注册到信令服务器
节点 B → 查询 A 的地址 → 得到 141.11.146.69:60847
```

### 3. UDP 打洞
```
节点 B → 发送 UDP 包 → 节点 A
节点 A → 收到后回复 → 节点 B
🎉 P2P 连接建立！
```

### 4. 保活机制
```
节点 B 每 2 秒发送 ping → 保持 NAT 映射
节点 A 收到后回复 pong → 双向保活
```

## 🐛 常见问题

### Q: 为什么节点 A 收不到节点 B 的消息？

A: 可能的原因：
1. NAT 类型不兼容（Symmetric NAT 对 Symmetric NAT）
2. 防火墙阻止了 UDP 流量
3. 信令服务器地址配置错误

### Q: STUN 服务器需要自己搭建吗？

A: 不需要！项目使用 Google 的免费 STUN 服务器 `stun.l.google.com:19302`

### Q: 信令服务器需要公网 IP 吗？

A: 
- 本地测试：不需要
- 跨网络测试：需要（可以用 Cloudflare Tunnel 等免费方案）

## 🌟 免费信令服务器方案

| 方案 | 难度 | 稳定性 | 推荐度 |
|------|------|--------|--------|
| 本地服务器 | ⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| Cloudflare Tunnel | ⭐⭐ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| ngrok | ⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| Railway.app | ⭐⭐⭐ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ |

详见 [docs/FREE_SIGNALING_SERVERS.md](docs/FREE_SIGNALING_SERVERS.md)

## 📖 延伸阅读

- [RFC 5389 - STUN](https://tools.ietf.org/html/rfc5389)
- [WebRTC 原理](https://webrtc.org/)
- [EasyTier 项目](https://github.com/EasyTier/EasyTier)

## 🙏 致谢

- Google - 免费 STUN 服务器
- Cloudflare - 免费 Tunnel 服务
- Pion - STUN 库

---

**⭐ 如果这个项目对你有帮助，请给个 Star！**
