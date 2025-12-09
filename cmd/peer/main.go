package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/pion/stun"
)

const (
	SIGNALING_SERVER = "https://p2p-simple-demo-production.up.railway.app"
	STUN_SERVER      = "stun.l.google.com:19302"
)

type PeerInfo struct {
	ID         string    `json:"id"`
	PublicAddr string    `json:"public_addr"`
	Timestamp  time.Time `json:"timestamp"`
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: go run peer_fixed.go <peer-id> [target-peer-id]")
		fmt.Println("示例:")
		fmt.Println("  终端1: go run peer_fixed.go A")
		fmt.Println("  终端2: go run peer_fixed.go B A")
		os.Exit(1)
	}

	myID := os.Args[1]
	var targetID string
	if len(os.Args) >= 3 {
		targetID = os.Args[2]
	}

	fmt.Printf("🚀 启动节点: %s\n", myID)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 1. 创建 UDP socket
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("0.0.0.0"), Port: 0})
	if err != nil {
		panic(err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	fmt.Printf("📍 本地地址: %s\n", localAddr)

	// 2. 通过 STUN 获取公网地址
	publicAddr, err := getPublicAddr(conn)
	if err != nil {
		fmt.Printf("❌ STUN 失败: %v\n", err)
		return
	}
	fmt.Printf("🌐 公网地址: %s\n", publicAddr)

	// 3. 向信令服务器注册
	if err := registerToSignaling(myID, publicAddr.String()); err != nil {
		fmt.Printf("❌ 注册失败: %v\n", err)
		return
	}
	fmt.Printf("✅ 已注册到信令服务器\n")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 4. 如果指定了目标节点，开始打洞
	if targetID != "" {
		fmt.Printf("\n🎯 目标节点: %s\n", targetID)
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		// 等待一下，确保对方也注册了
		time.Sleep(2 * time.Second)

		// 获取对端信息
		peerInfo, err := getPeerInfo(targetID)
		if err != nil {
			fmt.Printf("❌ 获取对端信息失败: %v\n", err)
			return
		}
		fmt.Printf("📥 对端地址: %s\n", peerInfo.PublicAddr)

		peerAddr, err := net.ResolveUDPAddr("udp", peerInfo.PublicAddr)
		if err != nil {
			fmt.Printf("❌ 解析地址失败: %v\n", err)
			return
		}

		// 开始打洞
		fmt.Println("\n🔨 开始 UDP 打洞...")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		go holePunching(conn, peerAddr, myID)
	}

	// 5. 接收消息
	fmt.Println("\n👂 等待消息...")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	buf := make([]byte, 1024)
	var connectedPeer *net.UDPAddr

	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			fmt.Printf("❌ 读取错误: %v\n", err)
			continue
		}

		message := string(buf[:n])

		// 忽略 STUN 响应
		if isSTUNMessage(buf[:n]) {
			continue
		}

		// 记录对端地址
		if connectedPeer == nil || connectedPeer.String() != addr.String() {
			connectedPeer = addr
			fmt.Printf("\n🎉 P2P 连接建立！对端: %s\n", addr)
			fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		}

		timestamp := time.Now().Format("15:04:05")
		fmt.Printf("[%s] 📨 收到消息: %s\n", timestamp, message)

		// 回复 pong（修复：判断消息是否包含 "ping"）
		if strings.Contains(message, "ping") {
			reply := fmt.Sprintf("pong from %s", myID)
			conn.WriteToUDP([]byte(reply), addr)
			fmt.Printf("[%s] 📤 已回复: %s\n", timestamp, reply)
		}
	}
}

// 通过 STUN 获取公网地址
func getPublicAddr(conn *net.UDPConn) (*net.UDPAddr, error) {
	stunAddr, err := net.ResolveUDPAddr("udp", STUN_SERVER)
	if err != nil {
		return nil, err
	}

	message := stun.MustBuild(stun.TransactionID, stun.BindingRequest)
	if _, err := conn.WriteToUDP(message.Raw, stunAddr); err != nil {
		return nil, err
	}

	conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	defer conn.SetReadDeadline(time.Time{})

	buf := make([]byte, 1024)
	n, _, err := conn.ReadFromUDP(buf)
	if err != nil {
		return nil, err
	}

	var response stun.Message
	response.Raw = buf[:n]
	if err := response.Decode(); err != nil {
		return nil, err
	}

	var xorAddr stun.XORMappedAddress
	if err := xorAddr.GetFrom(&response); err != nil {
		return nil, err
	}

	return &net.UDPAddr{IP: xorAddr.IP, Port: xorAddr.Port}, nil
}

// 注册到信令服务器
func registerToSignaling(id, publicAddr string) error {
	info := PeerInfo{
		ID:         id,
		PublicAddr: publicAddr,
	}

	data, _ := json.Marshal(info)
	resp, err := http.Post(SIGNALING_SERVER+"/register", "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("注册失败: %d", resp.StatusCode)
	}

	return nil
}

// 获取对端信息
func getPeerInfo(peerID string) (*PeerInfo, error) {
	resp, err := http.Get(fmt.Sprintf("%s/get_peer?id=%s", SIGNALING_SERVER, peerID))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("获取失败: %d", resp.StatusCode)
	}

	var info PeerInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

// UDP 打洞
func holePunching(conn *net.UDPConn, peerAddr *net.UDPAddr, myID string) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	count := 0
	for range ticker.C {
		count++
		message := fmt.Sprintf("ping from %s", myID)
		conn.WriteToUDP([]byte(message), peerAddr)

		timestamp := time.Now().Format("15:04:05")
		fmt.Printf("[%s] 🔨 发送打洞包 #%d 到 %s\n", timestamp, count, peerAddr)

		// 发送 20 次后降低频率
		if count >= 20 {
			ticker.Reset(2 * time.Second)
		}
	}
}

// 判断是否是 STUN 消息
func isSTUNMessage(data []byte) bool {
	if len(data) < 20 {
		return false
	}
	// STUN 消息的前两个字节
	return data[0] == 0x01 && (data[1] == 0x01 || data[1] == 0x11)
}
