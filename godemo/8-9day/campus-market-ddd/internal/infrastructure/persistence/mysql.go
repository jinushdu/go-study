// 数据库连接管理
package persistence

import (
	"fmt"
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/logger"

	"go.uber.org/zap"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// NewMySQLDB 创建 MySQL 连接（供 Wire 注入）
func NewMySQLDB(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		cfg.MySQL.Username,
		cfg.MySQL.Password,
		cfg.MySQL.Host,
		cfg.MySQL.Port,
		cfg.MySQL.Database,
	)

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Fatal("数据库连接失败", zap.Error(err))
	}

	// 自动建表（PO 模型，不是 entity！）
	if err := db.AutoMigrate(&UserModel{}, &GoodModel{}, &OrderModel{}); err != nil {
		logger.Fatal("自动建表失败", zap.Error(err))
	}

	logger.Info("MySQL 连接成功")
	return db
}
