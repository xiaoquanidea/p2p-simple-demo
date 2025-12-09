package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// 节点信息
type PeerInfo struct {
	ID         string    `json:"id"`
	PublicAddr string    `json:"public_addr"`
	Timestamp  time.Time `json:"timestamp"`
}

var (
	peers = make(map[string]PeerInfo) // 存储所有节点信息
	mu    sync.RWMutex
)

// 注册节点
func registerHandler(w http.ResponseWriter, r *http.Request) {
	var info PeerInfo
	if err := json.NewDecoder(r.Body).Decode(&info); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	info.Timestamp = time.Now()

	mu.Lock()
	peers[info.ID] = info
	mu.Unlock()

	fmt.Printf("✅ 节点注册: %s -> %s\n", info.ID, info.PublicAddr)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// 获取对端信息
func getPeerHandler(w http.ResponseWriter, r *http.Request) {
	peerID := r.URL.Query().Get("id")

	mu.RLock()
	info, ok := peers[peerID]
	mu.RUnlock()

	if !ok {
		http.Error(w, "peer not found", http.StatusNotFound)
		return
	}

	fmt.Printf("📤 返回节点信息: %s -> %s\n", info.ID, info.PublicAddr)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// 列出所有节点
func listPeersHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock()
	peerList := make([]PeerInfo, 0, len(peers))
	for _, p := range peers {
		peerList = append(peerList, p)
	}
	mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(peerList)
}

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
