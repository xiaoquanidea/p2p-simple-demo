# 最简单的 P2P 打洞示例

## 📚 原理说明

这个示例演示了 UDP 打洞的核心原理：

### 关键步骤

1. **STUN 获取公网地址**
   - 每个节点通过 STUN 服务器获取自己的公网 IP 和端口

2. **信令服务器交换地址**
   - 节点向信令服务器注册自己的公网地址
   - 节点从信令服务器获取对端的公网地址

3. **双向同时打洞**
   - 两个节点同时向对方的公网地址发送 UDP 包
   - 这会在各自的 NAT 上创建映射规则

4. **P2P 连接建立**
   - NAT 映射建立后，数据包可以直接通过
   - 不再需要中继服务器

## 🚀 运行步骤

### 步骤 1: 启动信令服务器

```bash
cd simple-demo
go run signaling_server.go
```

你会看到：
```
🚀 信令服务器启动在 http://localhost:8080
📋 API:
   POST /register       - 注册节点
   GET  /get_peer?id=X  - 获取节点信息
   GET  /list_peers     - 列出所有节点
```

### 步骤 2: 启动节点 A（新终端）

```bash
cd simple-demo
go run peer.go A
```

你会看到：
```
🚀 启动节点: A
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📍 本地地址: 0.0.0.0:xxxxx
🌐 公网地址: x.x.x.x:xxxxx
✅ 已注册到信令服务器
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

👂 等待消息...
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

### 步骤 3: 启动节点 B 并连接 A（新终端）

```bash
cd simple-demo
go run peer.go B A
```

你会看到：
```
🚀 启动节点: B
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📍 本地地址: 0.0.0.0:xxxxx
🌐 公网地址: x.x.x.x:xxxxx
✅ 已注册到信令服务器
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🎯 目标节点: A
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
📥 对端地址: x.x.x.x:xxxxx

🔨 开始 UDP 打洞...
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
[15:30:01] 🔨 发送打洞包 #1 到 x.x.x.x:xxxxx
[15:30:02] 🔨 发送打洞包 #2 到 x.x.x.x:xxxxx
...

👂 等待消息...
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

🎉 P2P 连接建立！对端: x.x.x.x:xxxxx
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
[15:30:03] 📨 收到消息: pong from A
```

## 🔍 观察要点

### 在信令服务器终端

你会看到节点注册和查询：
```
✅ 节点注册: A -> x.x.x.x:xxxxx
✅ 节点注册: B -> x.x.x.x:xxxxx
📤 返回节点信息: A -> x.x.x.x:xxxxx
```

### 在节点 A 终端

当 B 开始打洞后，A 会收到消息：
```
🎉 P2P 连接建立！对端: x.x.x.x:xxxxx
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
[15:30:03] 📨 收到消息: ping from B
[15:30:03] 📤 已回复: pong from A
```

### 在节点 B 终端

B 会收到 A 的回复：
```
[15:30:03] 📨 收到消息: pong from A
```

## 💡 核心原理图解

```
时刻 T0: 初始状态
  节点 A (192.168.1.2:50000) ←→ NAT_A ←→ 公网
  节点 B (192.168.1.5:50001) ←→ NAT_B ←→ 公网

时刻 T1: STUN 查询
  A → STUN: 我的公网地址是什么？
  STUN → A: 你是 A_public:60000
  
  B → STUN: 我的公网地址是什么？
  STUN → B: 你是 B_public:60001

时刻 T2: 注册到信令服务器
  A → Signaling: 我是 A, 地址是 A_public:60000
  B → Signaling: 我是 B, 地址是 B_public:60001

时刻 T3: B 获取 A 的地址
  B → Signaling: A 的地址是什么？
  Signaling → B: A 的地址是 A_public:60000

时刻 T4: 双向打洞
  B → NAT_B → NAT_A (被阻止，但 NAT_B 创建了映射)
  A → NAT_A → NAT_B (被阻止，但 NAT_A 创建了映射)

时刻 T5: 再次发包（成功！）
  B → NAT_B → NAT_A → A ✅
  A → NAT_A → NAT_B → B ✅
```

## 🎯 关键代码解析

### 1. STUN 获取公网地址
```go
func getPublicAddr(conn *net.UDPConn) (*net.UDPAddr, error) {
    // 向 STUN 服务器发送请求
    message := stun.MustBuild(stun.TransactionID, stun.BindingRequest)
    conn.WriteToUDP(message.Raw, stunAddr)
    
    // 接收响应，解析公网地址
    var xorAddr stun.XORMappedAddress
    xorAddr.GetFrom(&response)
    return &net.UDPAddr{IP: xorAddr.IP, Port: xorAddr.Port}, nil
}
```

### 2. 注册到信令服务器
```go
func registerToSignaling(id, publicAddr string) error {
    info := PeerInfo{ID: id, PublicAddr: publicAddr}
    data, _ := json.Marshal(info)
    http.Post(SIGNALING_SERVER+"/register", "application/json", bytes.NewBuffer(data))
}
```

### 3. UDP 打洞
```go
func holePunching(conn *net.UDPConn, peerAddr *net.UDPAddr, myID string) {
    ticker := time.NewTicker(500 * time.Millisecond)
    for range ticker.C {
        // 持续向对端发送 UDP 包
        message := fmt.Sprintf("ping from %s", myID)
        conn.WriteToUDP([]byte(message), peerAddr)
    }
}
```

## 🆚 对比原项目

### 原项目的问题

1. ❌ **没有信令服务器** - Monitor 不知道 Phone 的地址
2. ❌ **单向打洞** - 只有 Phone 发包，Monitor 被动等待
3. ❌ **保活包发错** - 发给 STUN 服务器而不是对端
4. ❌ **时序不同步** - Monitor 和 Phone 没有同时打洞

### 这个示例的改进

1. ✅ **有信令服务器** - 双方都能获取对方地址
2. ✅ **双向打洞** - 两边都主动发包（B 主动发，A 收到后回复）
3. ✅ **正确保活** - 持续向对端发包维持 NAT 映射
4. ✅ **时序同步** - 通过信令服务器协调

## 🧪 测试场景

### 场景 1: 本地测试（同一台机器）
```bash
# 终端 1
go run signaling_server.go

# 终端 2
go run peer.go A

# 终端 3
go run peer.go B A
```

### 场景 2: 局域网测试（不同机器）
```bash
# 机器 1 (假设 IP 是 192.168.1.100)
go run signaling_server.go

# 机器 2
# 修改 peer.go 中的 SIGNALING_SERVER = "http://192.168.1.100:8080"
go run peer.go A

# 机器 3
# 修改 peer.go 中的 SIGNALING_SERVER = "http://192.168.1.100:8080"
go run peer.go B A
```

### 场景 3: 真实 NAT 穿透测试
需要两台在不同网络的机器，信令服务器部署在公网。

## 📝 总结

这个示例展示了 P2P 打洞的最核心原理：

1. **STUN** - 获取公网地址
2. **信令** - 交换地址信息
3. **打洞** - 双向同时发包创建 NAT 映射
4. **保活** - 持续发包维持映射

理解了这个原理，你就理解了 EasyTier、WebRTC 等 P2P 技术的基础！
