// 数据库与 Redis 连接
package config

import (
	"campus-market/model"
	"context"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB
var RDB *redis.Client
var Ctx = context.Background()

// InitDB 初始化 MySQL 连接并自动建表
func InitDB() {
	if AppConfig == nil {
		panic("请先调用 LoadConfig 加载配置")
	}

	db, err := gorm.Open(mysql.Open(AppConfig.Database.DSN), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 自动建表（User / Good / Order）
	if err := db.AutoMigrate(&model.User{}, &model.Good{}, &model.Order{}); err != nil {
		panic("自动建表失败: " + err.Error())
	}

	DB = db
}

// InitRedis 初始化 Redis 连接
func InitRedis() {
	if AppConfig == nil {
		panic("请先调用 LoadConfig 加载配置")
	}

	rdb := redis.NewClient(&redis.Options{
		Addr:     AppConfig.Redis.Addr,
		Password: AppConfig.Redis.Password,
		DB:       AppConfig.Redis.DB,
	})

	if _, err := rdb.Ping(Ctx).Result(); err != nil {
		panic("Redis连接失败: " + err.Error())
	}

	RDB = rdb
}
