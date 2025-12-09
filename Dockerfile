FROM golang:1.21-alpine AS builder

WORKDIR /app

# 复制 go.mod 和 go.sum
COPY go.mod go.sum ./
RUN go mod download

# 复制源代码
COPY . .

# 编译信令服务器
RUN go build -o signaling cmd/signaling/main.go

# 最终镜像
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# 从 builder 复制编译好的二进制文件
COPY --from=builder /app/signaling .

# Railway 会自动设置 PORT 环境变量
EXPOSE 8080

CMD ["./signaling"]
