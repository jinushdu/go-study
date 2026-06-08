// 手动依赖注入（无需 Wire 工具即可编译运行）
// 安装 Wire 后运行 `wire` 可自动生成 wire_gen.go 替代本文件
package main

import (
	v1 "campus-market-ddd/api/v1"
	"campus-market-ddd/internal/application"
	"campus-market-ddd/internal/infrastructure/cache"
	"campus-market-ddd/internal/infrastructure/persistence"
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/jwt"
	"campus-market-ddd/pkg/logger"

	"github.com/gin-gonic/gin"
)

// App 应用实例
type App struct {
	Engine *gin.Engine
	Config *config.Config
}

// InitializeApp 手动组装所有依赖
func InitializeApp(configPath string) (*App, error) {
	// 1. 配置
	cfg := config.NewConfig(configPath)

	// 2. 日志
	logger.InitLogger()

	// 3. 数据库
	db := persistence.NewMySQLDB(cfg)

	// 4. 仓储实现
	userRepo := persistence.NewMySQLUserRepo(db)
	goodRepo := persistence.NewMySQLGoodRepo(db)
	orderRepo := persistence.NewMySQLOrderRepo(db)
	orderTxMgr := persistence.NewMySQLOrderTxManager(db)

	// 5. 缓存
	goodCache := cache.NewRedisGoodCache(cfg)

	// 6. 工具
	jwtSvc := jwt.NewService(cfg)

	// 7. 应用层
	userUC := application.NewUserUsecase(userRepo, jwtSvc)
	goodUC := application.NewGoodUsecase(goodRepo, goodCache)
	orderUC := application.NewOrderUsecase(orderRepo, goodRepo, goodCache, orderTxMgr)

	// 8. 接口层
	userHandler := v1.NewUserHandler(userUC)
	goodHandler := v1.NewGoodHandler(goodUC)
	orderHandler := v1.NewOrderHandler(orderUC)
	uploadHandler := v1.NewUploadHandler()

	// 9. 路由
	router := NewRouter(cfg, jwtSvc, userHandler, goodHandler, orderHandler, uploadHandler)

	return &App{Engine: router, Config: cfg}, nil
}
