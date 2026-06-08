// Viper 配置管理模块
// 从 ./configs/config.yaml 读取配置，支持环境变量覆盖
package config

import (
	"fmt"
	"log"
	"time"

	"github.com/spf13/viper"
)

// ========== 配置结构体 ==========

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	MySQL     MySQLConfig     `mapstructure:"mysql"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	RateLimit RateLimitConfig `mapstructure:"ratelimit"`
}

type ServerConfig struct {
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

type MySQLConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Username string `mapstructure:"username"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type JWTConfig struct {
	Secret string        `mapstructure:"secret"`
	Expire time.Duration `mapstructure:"expire"`
}

type RateLimitConfig struct {
	Rate     float64 `mapstructure:"rate"`     // 每秒生成令牌数
	Capacity int64   `mapstructure:"capacity"` // 桶容量
}

// AppConfig 全局配置实例（值类型，InitConfig 后可直接使用）
var AppConfig Config

// InitConfig 使用 Viper 读取 YAML 配置文件并解析为 AppConfig
func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	// 环境变量覆盖（生产环境安全实践）
	viper.BindEnv("mysql.password", "DB_PASSWORD")
	viper.BindEnv("redis.password", "REDIS_PASSWORD")
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("server.port", "SERVER_PORT")
	viper.BindEnv("server.mode", "GIN_MODE")

	// 设置默认值
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("jwt.expire", 24*time.Hour)
	viper.SetDefault("ratelimit.rate", 100)
	viper.SetDefault("ratelimit.capacity", 100)

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("[WARNING] 未找到 config.yaml，使用默认配置: %v", err)
	}

	if err := viper.Unmarshal(&AppConfig); err != nil {
		log.Fatalf("解析配置失败: %v", err)
	}
}

// GetDSN 根据 MySQL 配置构建 GORM 连接字符串
func GetDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		AppConfig.MySQL.Username,
		AppConfig.MySQL.Password,
		AppConfig.MySQL.Host,
		AppConfig.MySQL.Port,
		AppConfig.MySQL.Database,
	)
}

// GetRedisAddr 根据 Redis 配置构建连接地址
func GetRedisAddr() string {
	return fmt.Sprintf("%s:%d", AppConfig.Redis.Host, AppConfig.Redis.Port)
}

// GetServerAddr 根据 Server 配置构建监听地址
func GetServerAddr() string {
	return fmt.Sprintf(":%d", AppConfig.Server.Port)
}
