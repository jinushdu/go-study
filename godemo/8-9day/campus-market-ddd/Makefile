.PHONY: run restart build test clean wire swagger

PORT := 8088

# 启动服务（自动杀旧进程）
restart:
	@echo "🔪 Killing old process on port $(PORT)..."
	@for pid in $$(netstat -ano | grep ":$(PORT) " | grep LISTENING | awk '{print $$5}' | sort -u); do \
		taskkill //PID $$pid //F 2>/dev/null && echo "  killed PID $$pid"; \
	done || true
	@echo "🔨 Building..."
	@go build -o campus-market-ddd.exe ./cmd/server/
	@echo "🚀 Starting http://localhost:$(PORT)"
	@./campus-market-ddd.exe

# 启动服务（不杀旧进程）
run:
	go run ./cmd/server/

# 构建
build:
	go build -o campus-market-ddd.exe ./cmd/server/

# 测试
test:
	go test ./...

# 清理
clean:
	@rm -f campus-market-ddd.exe
	@echo "Cleaned"

# Wire 依赖注入代码生成
wire:
	cd cmd/server && wire

# Swagger 文档生成
swagger:
	swag init -g cmd/server/main.go -o docs/
