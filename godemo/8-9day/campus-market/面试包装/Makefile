# ============================================================
# 校园二手交易平台 - Makefile
# ============================================================

APP_NAME   := campus-market
MAIN_FILE  := main.go
CONFIG     := config.yaml

.PHONY: help build run test clean tidy swagger

help: ## 显示所有可用命令
	@echo "校园二手交易平台 - 命令列表"
	@echo "=========================================="
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

build: ## 编译项目
	@echo "🔨 编译中..."
	go build -o $(APP_NAME).exe $(MAIN_FILE)
	@echo "✅ 编译完成: $(APP_NAME).exe"

run: ## 启动服务（需要 MySQL + Redis）
	@echo "🚀 启动服务..."
	go run $(MAIN_FILE)

test: ## 运行全流程集成测试
	@echo "🧪 运行测试..."
	go test -v -run TestFullFlow -count=1 -timeout 60s

test-all: ## 运行所有测试（含Swagger + Recovery）
	@echo "🧪 运行全部测试..."
	go test -v -count=1 -timeout 60s

clean: ## 清理编译产物
	@echo "🧹 清理中..."
	rm -f $(APP_NAME).exe
	@echo "✅ 清理完成"

tidy: ## 整理依赖
	go mod tidy
	@echo "✅ 依赖整理完成"

swagger: ## 重新生成 Swagger 文档
	@echo "📄 生成 Swagger 文档..."
	swag init -g $(MAIN_FILE) -o docs
	@echo "✅ Swagger 文档已更新"

dev: ## 开发模式：编译+运行
	build run

.DEFAULT_GOAL := help
