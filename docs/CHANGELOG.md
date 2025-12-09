# 更新日志

## 2024-12-09 - 清理和修复

### 🔧 修复的问题

**问题：** A 节点收到 B 的 ping 消息，但不回复 pong

**原因：** 消息匹配逻辑错误
```go
// ❌ 错误的代码
if message == "ping" {
    // 永远不会匹配，因为实际消息是 "ping from B"
}
```

**修复：** 使用 `strings.Contains` 进行模糊匹配
```go
// ✅ 正确的代码
if strings.Contains(message, "ping") {
    reply := fmt.Sprintf("pong from %s", myID)
    conn.WriteToUDP([]byte(reply), addr)
}
```

### 🗑️ 清理的文件

- ❌ 删除：`peer.go`（旧版本，有 bug）
- ✅ 保留：`peer_fixed.go` → 重命名为 `peer.go`

### ✅ 验证结果

运行测试后的输出：
```
节点 A:
  🎉 P2P 连接建立！对端: 141.11.146.69:61949
  [18:32:03] 📨 收到消息: ping from B
  [18:32:03] 📤 已回复: pong from A  ← ✅ 成功回复

节点 B:
  🎉 P2P 连接建立！对端: 141.11.146.69:60847
  [18:32:03] 📨 收到消息: pong from A  ← ✅ 成功收到
```

### 📁 当前文件列表

```
simple-demo/
├── signaling_server.go  # 信令服务器
├── peer.go              # 节点程序（已修复）
├── run.sh               # 快速启动脚本
├── test.sh              # 测试脚本
├── README.md            # 详细说明
├── QUICKSTART.md        # 快速开始
├── PRINCIPLE.md         # 原理详解
├── NO_PUBLIC_SERVER.md  # 无公网服务器方案
└── CHANGELOG.md         # 本文件
```

### 🚀 使用方法

```bash
# 方法 1: 使用脚本
./run.sh

# 方法 2: 手动运行
# 终端 1
go run signaling_server.go

# 终端 2
go run peer.go A

# 终端 3
go run peer.go B A
```

### ✨ 核心特性

- ✅ 双向 P2P 通信
- ✅ 自动 NAT 穿透
- ✅ 使用免费 STUN 服务器
- ✅ 本地信令服务器
- ✅ 保活机制
- ✅ 清晰的日志输出
