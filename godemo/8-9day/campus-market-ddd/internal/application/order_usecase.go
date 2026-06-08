// 订单应用层：用例编排
package application

import (
	"context"
	"campus-market-ddd/internal/domain"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
	"campus-market-ddd/internal/domain/service"
)

// OrderUsecase 订单用例
type OrderUsecase struct {
	orderRepo     repository.OrderRepository
	goodRepo      repository.GoodRepository
	goodCache     repository.GoodCache
	orderTxMgr    repository.OrderTxManager
	orderSvc      *service.OrderDomainService
}

func NewOrderUsecase(
	orderRepo repository.OrderRepository,
	goodRepo repository.GoodRepository,
	goodCache repository.GoodCache,
	orderTxMgr repository.OrderTxManager,
) *OrderUsecase {
	return &OrderUsecase{
		orderRepo:  orderRepo,
		goodRepo:   goodRepo,
		goodCache:  goodCache,
		orderTxMgr: orderTxMgr,
		orderSvc:   service.NewOrderDomainService(),
	}
}

// ========== 用例方法 ==========

// CreateOrder 下单（事务保证原子性）
func (uc *OrderUsecase) CreateOrder(ctx context.Context, buyerID, goodID uint) (*entity.Order, error) {
	// 1. 查询商品（事务外查询）
	good, err := uc.goodRepo.FindByID(ctx, goodID)
	if err != nil {
		return nil, err
	}

	// 2. 领域校验（跨实体规则）
	if err := uc.orderSvc.ValidatePurchase(good, buyerID); err != nil {
		return nil, err
	}

	// 3. 在事务中执行下单操作
	var order *entity.Order
	err = uc.orderTxMgr.WithinTx(ctx, func(txOrderRepo repository.OrderRepository, txGoodRepo repository.GoodRepository) error {
		// 事务内：重新查询商品（加行锁）
		goodInTx, err := txGoodRepo.FindByID(ctx, goodID)
		if err != nil {
			return err
		}

		// 执行购买（领域服务）
		o, err := uc.orderSvc.ExecutePurchase(goodInTx, buyerID, goodInTx.Price)
		if err != nil {
			return err
		}

		// 创建订单
		if err := txOrderRepo.Create(ctx, o); err != nil {
			return err
		}

		// 更新商品状态
		if err := txGoodRepo.Update(ctx, goodInTx); err != nil {
			return err
		}

		order = o
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 4. 清除商品缓存
	_ = uc.goodCache.Delete(ctx, goodID)

	return order, nil
}

// GetMyOrders 获取我的订单（买方 + 卖方）
func (uc *OrderUsecase) GetMyOrders(ctx context.Context, userID uint) (*MyOrdersResult, error) {
	buyerOrders, _ := uc.orderRepo.FindByBuyerID(ctx, userID)
	sellerOrders, _ := uc.orderRepo.FindBySellerID(ctx, userID)

	return &MyOrdersResult{
		BuyerOrders:  buyerOrders,
		SellerOrders: sellerOrders,
	}, nil
}

// GetOrderDetail 获取订单详情
func (uc *OrderUsecase) GetOrderDetail(ctx context.Context, orderID, userID uint) (*entity.Order, error) {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	if !order.CanBeViewedBy(userID) {
		return nil, domain.ErrOrderNotOwned
	}

	return order, nil
}

// ConfirmOrder 确认收货
func (uc *OrderUsecase) ConfirmOrder(ctx context.Context, orderID, userID uint) error {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	if !order.CanBeConfirmedBy(userID) {
		return domain.ErrOrderNotOwned
	}

	if err := order.Confirm(); err != nil {
		return err
	}

	return uc.orderRepo.UpdateStatus(ctx, orderID, order.Status)
}

// CancelOrder 取消订单（恢复商品在售 + 订单取消）
func (uc *OrderUsecase) CancelOrder(ctx context.Context, orderID, userID uint) error {
	order, err := uc.orderRepo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}

	if !order.CanBeCancelledBy(userID) {
		return domain.ErrOrderNotOwned
	}

	good, err := uc.goodRepo.FindByID(ctx, order.GoodID)
	if err != nil {
		return err
	}

	// 在事务中：取消订单 + 恢复商品状态
	err = uc.orderTxMgr.WithinTx(ctx, func(txOrderRepo repository.OrderRepository, txGoodRepo repository.GoodRepository) error {
		if err := uc.orderSvc.ExecuteCancel(order, good); err != nil {
			return err
		}

		if err := txOrderRepo.UpdateStatus(ctx, orderID, order.Status); err != nil {
			return err
		}

		if err := txGoodRepo.UpdateStatus(ctx, good.ID, good.Status); err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return err
	}

	// 清除商品缓存
	_ = uc.goodCache.Delete(ctx, good.ID)

	return nil
}

// ========== DTO ==========

type MyOrdersResult struct {
	BuyerOrders  []entity.Order `json:"buyer_orders"`
	SellerOrders []entity.Order `json:"seller_orders"`
}
