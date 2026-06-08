// 数据库与 Redis 连接
package config

import (
	"campus-market/model"
	"campus-market/pkg/logger"
	"context"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB
var RDB *redis.Client
var Ctx = context.Background()

// InitDB 初始化 MySQL 连接并自动建表
func InitDB() {
	dsn := GetDSN()

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("数据库连接失败", zap.Error(err))
	}

	// 自动建表（User / Good / Order）
	if err := db.AutoMigrate(&model.User{}, &model.Good{}, &model.Order{}); err != nil {
		logger.Fatal("自动建表失败", zap.Error(err))
	}

	DB = db
}

// InitRedis 初始化 Redis 连接
func InitRedis() {
	rdb := redis.NewClient(&redis.Options{
		Addr:     GetRedisAddr(),
		Password: AppConfig.Redis.Password,
		DB:       AppConfig.Redis.DB,
	})

	if _, err := rdb.Ping(Ctx).Result(); err != nil {
		logger.Fatal("Redis连接失败", zap.Error(err))
	}

	RDB = rdb
}
