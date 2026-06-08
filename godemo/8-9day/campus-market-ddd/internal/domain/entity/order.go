// 订单充血实体
package entity

import (
	"campus-market-ddd/internal/domain"
	"fmt"
	"github.com/google/uuid"
)

// OrderStatus 订单状态（值对象）
type OrderStatus int

const (
	OrderStatusPending   OrderStatus = 1 // 待确认
	OrderStatusCompleted OrderStatus = 2 // 已完成
	OrderStatusCancelled OrderStatus = 3 // 已取消
)

// Order 订单聚合根
// 订单管理着自身 + 关联商品的状态一致性
type Order struct {
	ID       uint
	OrderNo  string // 订单号（ORD + UUID 前缀）
	BuyerID  uint
	SellerID uint
	GoodID   uint
	Price    float64
	Status   OrderStatus
}

// NewOrder 工厂方法：创建订单
func NewOrder(buyerID, sellerID, goodID uint, price float64) *Order {
	return &Order{
		OrderNo:  generateOrderNo(),
		BuyerID:  buyerID,
		SellerID: sellerID,
		GoodID:   goodID,
		Price:    price,
		Status:   OrderStatusPending,
	}
}

// ========== 领域行为 ==========

// Confirm 确认收货
// 业务规则：只有待确认状态的订单才能确认
func (o *Order) Confirm() error {
	if o.Status != OrderStatusPending {
		return domain.ErrOrderCannotConfirm
	}
	o.Status = OrderStatusCompleted
	return nil
}

// Cancel 取消订单
// 业务规则：只有待确认状态的订单才能取消
func (o *Order) Cancel() error {
	if o.Status != OrderStatusPending {
		return domain.ErrOrderCannotCancel
	}
	o.Status = OrderStatusCancelled
	return nil
}

// CanBeViewedBy 是否可以被某用户查看
func (o *Order) CanBeViewedBy(userID uint) bool {
	return o.BuyerID == userID || o.SellerID == userID
}

// CanBeOperatedBy 是否可以被某用户操作（确认、取消）
func (o *Order) CanBeConfirmedBy(userID uint) bool {
	return o.BuyerID == userID
}

func (o *Order) CanBeCancelledBy(userID uint) bool {
	return o.BuyerID == userID
}

// StatusLabel 状态中文标签
func (o *Order) StatusLabel() string {
	switch o.Status {
	case OrderStatusPending:
		return "待确认"
	case OrderStatusCompleted:
		return "已完成"
	case OrderStatusCancelled:
		return "已取消"
	default:
		return "未知"
	}
}

// ========== 私有工具 ==========

func generateOrderNo() string {
	return fmt.Sprintf("ORD%s", uuid.New().String()[:16])
}
