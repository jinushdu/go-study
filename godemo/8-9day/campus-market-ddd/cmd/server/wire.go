// Wire 依赖注入定义（需要安装 google/wire 后自动生成 wire_gen.go）
//
//go:build wireinject
// +build wireinject

package main

import (
	v1 "campus-market-ddd/api/v1"
	"campus-market-ddd/internal/application"
	"campus-market-ddd/internal/infrastructure/cache"
	"campus-market-ddd/internal/infrastructure/persistence"
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/jwt"
	"campus-market-ddd/pkg/logger"

	"github.com/google/wire"
)

func InitializeApp(configPath string) (*App, error) {
	wire.Build(
		config.NewConfig,
		logger.InitLogger,
		persistence.NewMySQLDB,
		persistence.NewMySQLUserRepo,
		persistence.NewMySQLGoodRepo,
		persistence.NewMySQLOrderRepo,
		persistence.NewMySQLOrderTxManager,
		cache.NewRedisGoodCache,
		jwt.NewService,
		application.NewUserUsecase,
		application.NewGoodUsecase,
		application.NewOrderUsecase,
		v1.NewUserHandler,
		v1.NewGoodHandler,
		v1.NewOrderHandler,
		v1.NewUploadHandler,
		NewRouter,
		wire.Struct(new(App), "Engine", "Config"),
	)
	return nil, nil
}
