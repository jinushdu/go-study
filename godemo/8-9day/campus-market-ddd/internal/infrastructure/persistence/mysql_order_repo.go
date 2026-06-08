// 订单仓储的 MySQL 实现
package persistence

import (
	"context"
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
	"errors"

	"gorm.io/gorm"
)

// 编译期验证实现接口
var _ repository.OrderRepository = (*mysqlOrderRepo)(nil)
var _ repository.OrderTxManager = (*mysqlOrderTxManager)(nil)

// mysqlOrderRepo 基础订单仓储
type mysqlOrderRepo struct {
	db *gorm.DB
}

// mysqlOrderTxManager 订单事务管理器
type mysqlOrderTxManager struct {
	db *gorm.DB
}

func NewMySQLOrderRepo(db *gorm.DB) repository.OrderRepository {
	return &mysqlOrderRepo{db: db}
}

func NewMySQLOrderTxManager(db *gorm.DB) repository.OrderTxManager {
	return &mysqlOrderTxManager{db: db}
}

// ========== mysqlOrderRepo 实现 OrderRepository ==========

func (r *mysqlOrderRepo) Create(ctx context.Context, order *entity.Order) error {
	var m OrderModel
	m.FromEntity(order)

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	order.ID = m.ID
	return nil
}

func (r *mysqlOrderRepo) FindByID(ctx context.Context, id uint) (*entity.Order, error) {
	var m OrderModel
	if err := r.db.WithContext(ctx).First(&m, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrOrderNotFound
		}
		return nil, err
	}
	return m.ToEntity(), nil
}

func (r *mysqlOrderRepo) FindByBuyerID(ctx context.Context, buyerID uint) ([]entity.Order, error) {
	var models []OrderModel
	if err := r.db.WithContext(ctx).Where("buyer_id = ?", buyerID).
		Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}

	orders := make([]entity.Order, len(models))
	for i, m := range models {
		orders[i] = *m.ToEntity()
	}
	return orders, nil
}

func (r *mysqlOrderRepo) FindBySellerID(ctx context.Context, sellerID uint) ([]entity.Order, error) {
	var models []OrderModel
	if err := r.db.WithContext(ctx).Where("seller_id = ?", sellerID).
		Order("created_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}

	orders := make([]entity.Order, len(models))
	for i, m := range models {
		orders[i] = *m.ToEntity()
	}
	return orders, nil
}

func (r *mysqlOrderRepo) UpdateStatus(ctx context.Context, id uint, status entity.OrderStatus) error {
	return r.db.WithContext(ctx).Model(&OrderModel{}).Where("id = ?", id).
		Update("status", int(status)).Error
}

// ========== mysqlOrderTxManager 实现 OrderTxManager ==========

// WithinTx 在数据库事务中执行业务操作
// 自动处理 Begin / Commit / Rollback，以及 panic 恢复
func (m *mysqlOrderTxManager) WithinTx(ctx context.Context, fn func(txOrderRepo repository.OrderRepository, txGoodRepo repository.GoodRepository) error) error {
	tx := m.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// 创建事务内的仓储实例
	txOrderRepo := &mysqlOrderRepo{db: tx}
	txGoodRepo := &mysqlGoodRepo{db: tx}

	// panic 保护
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // 重新抛出，让上层的 Recovery 中间件处理
		}
	}()

	if err := fn(txOrderRepo, txGoodRepo); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
