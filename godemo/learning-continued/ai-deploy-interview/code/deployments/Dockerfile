# deployments/Dockerfile
# 多阶段构建：编译阶段 + 运行阶段

# ── 阶段1：编译 ──
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /build

# 利用 Docker 缓存层：先复制 go.mod/go.sum
COPY go.mod go.sum ./
RUN go mod download

# 复制源码并编译
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-s -w" -o /app ./cmd/server

# ── 阶段2：运行 ──
FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata curl
ENV TZ=Asia/Shanghai

WORKDIR /app

# 只复制编译产物和配置文件
COPY --from=builder /app .
COPY configs/ ./configs/

# 创建上传目录
RUN mkdir -p /app/uploads

EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1

ENTRYPOINT ["./app", "configs/config.yaml"]
