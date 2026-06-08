// 用户仓储接口（在领域层定义，在基础设施层实现）
package repository

import (
	"context"
	"campus-market-ddd/internal/domain/entity"
)

// UserRepository 用户仓储接口
// 领域层只定义接口，不关心底层是 MySQL 还是 PostgreSQL
type UserRepository interface {
	// Create 创建用户
	Create(ctx context.Context, user *entity.User) error

	// FindByID 根据ID查找用户
	FindByID(ctx context.Context, id uint) (*entity.User, error)

	// FindByUsername 根据用户名查找用户
	FindByUsername(ctx context.Context, username string) (*entity.User, error)

	// Update 更新用户
	Update(ctx context.Context, user *entity.User) error
}
