.PHONY: help install run-signaling run-peer-a run-peer-b test clean build

help:
	@echo "P2P 打洞示例 - 可用命令："
	@echo ""
	@echo "  make install          - 安装依赖"
	@echo "  make run-signaling    - 运行信令服务器"
	@echo "  make run-peer-a       - 运行节点 A"
	@echo "  make run-peer-b       - 运行节点 B（连接到 A）"
	@echo "  make test             - 运行测试"
	@echo "  make build            - 编译可执行文件"
	@echo "  make clean            - 清理编译文件"
	@echo ""

install:
	@echo "📦 安装 Go 依赖..."
	go mod download
	@echo "✅ 依赖安装完成"

run-signaling:
	@echo "🚀 启动信令服务器..."
	go run cmd/signaling/main.go

run-peer-a:
	@echo "🚀 启动节点 A..."
	go run cmd/peer/main.go A

run-peer-b:
	@echo "🚀 启动节点 B（连接到 A）..."
	go run cmd/peer/main.go B A

test:
	@echo "🧪 运行测试..."
	@./test.sh

build:
	@echo "🔨 编译可执行文件..."
	@mkdir -p bin
	go build -o bin/signaling cmd/signaling/main.go
	go build -o bin/peer cmd/peer/main.go
	@echo "✅ 编译完成！可执行文件在 bin/ 目录"
	@echo ""
	@echo "运行方式："
	@echo "  终端 1: ./bin/signaling"
	@echo "  终端 2: ./bin/peer A"
	@echo "  终端 3: ./bin/peer B A"

clean:
	@echo "🗑️  清理编译文件..."
	rm -rf bin/
	@echo "✅ 清理完成"
