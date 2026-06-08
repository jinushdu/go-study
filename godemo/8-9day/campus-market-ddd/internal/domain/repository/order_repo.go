// 订单仓储接口
package repository

import (
	"context"
	"campus-market-ddd/internal/domain/entity"
)

// OrderRepository 订单仓储接口
type OrderRepository interface {
	// Create 创建订单
	Create(ctx context.Context, order *entity.Order) error

	// FindByID 根据ID查找订单
	FindByID(ctx context.Context, id uint) (*entity.Order, error)

	// FindByBuyerID 查询买家所有订单
	FindByBuyerID(ctx context.Context, buyerID uint) ([]entity.Order, error)

	// FindBySellerID 查询卖家所有订单
	FindBySellerID(ctx context.Context, sellerID uint) ([]entity.Order, error)

	// UpdateStatus 更新订单状态
	UpdateStatus(ctx context.Context, id uint, status entity.OrderStatus) error
}

// OrderTxManager 订单事务管理器
// 将事务逻辑从仓储接口中分离
type OrderTxManager interface {
	// WithinTx 在事务中执行操作
	// 自动处理 Begin/Commit/Rollback
	WithinTx(ctx context.Context, fn func(txOrderRepo OrderRepository, txGoodRepo GoodRepository) error) error
}
