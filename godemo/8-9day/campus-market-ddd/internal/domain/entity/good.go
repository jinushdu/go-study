// 商品充血实体
package entity

import (
	"campus-market-ddd/internal/domain"
	"unicode/utf8"
)

// GoodStatus 商品状态（值对象）
type GoodStatus int

const (
	GoodStatusOnSale   GoodStatus = 1 // 在售
	GoodStatusSold     GoodStatus = 2 // 已售出
	GoodStatusOffShelf GoodStatus = 3 // 已下架
)

// Good 商品实体
type Good struct {
	ID          uint
	SellerID    uint
	Title       string
	Description string
	Price       float64
	Status      GoodStatus

	// 非持久化字段（查询时填充，不是数据库列）
	SellerNickname string `gorm:"-"` // 卖家昵称（列表展示用）
}

// NewGood 工厂方法：创建商品
func NewGood(sellerID uint, title, description string, price float64) (*Good, error) {
	// 领域校验
	if utf8.RuneCountInString(title) < 1 || utf8.RuneCountInString(title) > 100 {
		return nil, domain.ErrInvalidGoodTitle
	}
	if price <= 0 || price > 999999 {
		return nil, domain.ErrInvalidGoodPrice
	}

	return &Good{
		SellerID:    sellerID,
		Title:       title,
		Description: description,
		Price:       price,
		Status:      GoodStatusOnSale, // 新商品默认在售
	}, nil
}

// ========== 领域行为 ==========

// CanBePurchased 是否可被购买
func (g *Good) CanBePurchased() bool {
	return g.Status == GoodStatusOnSale
}

// IsOwnedBy 是否属于某用户
func (g *Good) IsOwnedBy(userID uint) bool {
	return g.SellerID == userID
}

// MarkAsSold 标记为已售出
func (g *Good) MarkAsSold() error {
	if g.Status != GoodStatusOnSale {
		return domain.ErrGoodNotOnSale
	}
	g.Status = GoodStatusSold
	return nil
}

// RestoreToOnSale 恢复在售状态（取消订单时）
func (g *Good) RestoreToOnSale() error {
	if g.Status != GoodStatusSold {
		return domain.ErrGoodNotSold
	}
	g.Status = GoodStatusOnSale
	return nil
}

// Update 更新商品信息
func (g *Good) Update(title, description string, price float64) error {
	if utf8.RuneCountInString(title) < 1 || utf8.RuneCountInString(title) > 100 {
		return domain.ErrInvalidGoodTitle
	}
	if price <= 0 || price > 999999 {
		return domain.ErrInvalidGoodPrice
	}
	g.Title = title
	g.Description = description
	g.Price = price
	return nil
}

// StatusLabel 状态中文标签（展示用）
func (g *Good) StatusLabel() string {
	switch g.Status {
	case GoodStatusOnSale:
		return "在售"
	case GoodStatusSold:
		return "已售出"
	case GoodStatusOffShelf:
		return "已下架"
	default:
		return "未知"
	}
}
