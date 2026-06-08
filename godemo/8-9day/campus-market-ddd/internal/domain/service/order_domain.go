// 订单领域服务
// 当业务规则涉及多个实体时才需要领域服务
package service

import (
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
)

// OrderDomainService 订单领域服务
// 处理跨实体的核心业务规则
type OrderDomainService struct{}

func NewOrderDomainService() *OrderDomainService {
	return &OrderDomainService{}
}

// ValidatePurchase 校验购买规则（跨 Good + User 实体）
// 规则：
// 1. 商品必须在售
// 2. 买家不能是卖家
func (s *OrderDomainService) ValidatePurchase(good *entity.Good, buyerID uint) error {
	if !good.CanBePurchased() {
		return domain.ErrGoodNotOnSale
	}

	if good.IsOwnedBy(buyerID) {
		return domain.ErrCannotBuyOwnGood
	}

	return nil
}

// ExecutePurchase 执行购买：商品标记为已售 + 创建订单
// 这是一个领域操作，放在领域服务中，不涉及数据库调用
func (s *OrderDomainService) ExecutePurchase(good *entity.Good, buyerID uint, price float64) (*entity.Order, error) {
	if err := s.ValidatePurchase(good, buyerID); err != nil {
		return nil, err
	}

	// 1. 商品标记为已售
	if err := good.MarkAsSold(); err != nil {
		return nil, err
	}

	// 2. 创建订单
	order := entity.NewOrder(buyerID, good.SellerID, good.ID, price)

	return order, nil
}

// ExecuteCancel 执行取消：订单取消 + 商品恢复在售
func (s *OrderDomainService) ExecuteCancel(order *entity.Order, good *entity.Good) error {
	if err := order.Cancel(); err != nil {
		return err
	}

	if err := good.RestoreToOnSale(); err != nil {
		return err
	}

	return nil
}
