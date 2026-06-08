// 商品仓储接口
package repository

import (
	"context"
	"campus-market-ddd/internal/domain/entity"
)

// GoodRepository 商品仓储接口
type GoodRepository interface {
	// Create 创建商品
	Create(ctx context.Context, good *entity.Good) error

	// FindByID 根据ID查找商品
	FindByID(ctx context.Context, id uint) (*entity.Good, error)

	// Update 更新商品
	Update(ctx context.Context, good *entity.Good) error

	// DeleteByID 根据ID删除商品（需带 userID 做权限校验）
	DeleteByID(ctx context.Context, id, userID uint) error

	// FindOnSale 分页查询在售商品
	FindOnSale(ctx context.Context, page, pageSize int) ([]entity.Good, int64, error)

	// SearchByKeyword 按关键词搜索在售商品
	SearchByKeyword(ctx context.Context, keyword string, page, pageSize int) ([]entity.Good, int64, error)

	// UpdateStatus 更新商品状态（事务中使用）
	UpdateStatus(ctx context.Context, id uint, status entity.GoodStatus) error
}

// GoodCache 商品缓存接口（也定义在领域层）
type GoodCache interface {
	Get(ctx context.Context, id uint) (*entity.Good, error)
	Set(ctx context.Context, good *entity.Good) error
	Delete(ctx context.Context, id uint) error
}
