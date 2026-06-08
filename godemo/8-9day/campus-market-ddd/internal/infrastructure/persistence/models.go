// 数据库持久化对象（PO）
// 与领域实体（Entity）分离——这是 DDD 的关键设计
package persistence

import (
	"campus-market-ddd/internal/domain/entity"
	"gorm.io/gorm"
)

// ========== 数据库模型 ==========

type UserModel struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;size:64;not null"`
	Password string `gorm:"size:255;not null"`
	Nickname string `gorm:"size:64"`
	Phone    string `gorm:"size:20"`
}

func (UserModel) TableName() string { return "users" }

// ToEntity PO → Entity
func (m *UserModel) ToEntity() *entity.User {
	return &entity.User{
		ID:       m.ID,
		Username: m.Username,
		Password: m.Password,
		Nickname: m.Nickname,
		Phone:    m.Phone,
	}
}

// FromEntity Entity → PO
func (m *UserModel) FromEntity(u *entity.User) {
	m.ID = u.ID
	m.Username = u.Username
	m.Password = u.Password
	m.Nickname = u.Nickname
	m.Phone = u.Phone
}

// ===================================

type GoodModel struct {
	gorm.Model
	UserID      uint    `gorm:"index;not null"`
	Title       string  `gorm:"size:200;not null"`
	Description string  `gorm:"type:text"`
	Price       float64 `gorm:"type:decimal(10,2);not null"`
	Status      int     `gorm:"default:1;index"`
}

func (GoodModel) TableName() string { return "goods" }

func (m *GoodModel) ToEntity() *entity.Good {
	return &entity.Good{
		ID:          m.ID,
		SellerID:    m.UserID,
		Title:       m.Title,
		Description: m.Description,
		Price:       m.Price,
		Status:      entity.GoodStatus(m.Status),
	}
}

func (m *GoodModel) FromEntity(g *entity.Good) {
	m.ID = g.ID
	m.UserID = g.SellerID
	m.Title = g.Title
	m.Description = g.Description
	m.Price = g.Price
	m.Status = int(g.Status)
}

// ===================================

type OrderModel struct {
	gorm.Model
	OrderNo  string  `gorm:"uniqueIndex;size:32;not null"`
	BuyerID  uint    `gorm:"index;not null"`
	SellerID uint    `gorm:"index;not null"`
	GoodID   uint    `gorm:"index;not null"`
	Price    float64 `gorm:"type:decimal(10,2);not null"`
	Status   int     `gorm:"default:1;index"`
}

func (OrderModel) TableName() string { return "orders" }

func (m *OrderModel) ToEntity() *entity.Order {
	return &entity.Order{
		ID:       m.ID,
		OrderNo:  m.OrderNo,
		BuyerID:  m.BuyerID,
		SellerID: m.SellerID,
		GoodID:   m.GoodID,
		Price:    m.Price,
		Status:   entity.OrderStatus(m.Status),
	}
}

func (m *OrderModel) FromEntity(o *entity.Order) {
	m.ID = o.ID
	m.OrderNo = o.OrderNo
	m.BuyerID = o.BuyerID
	m.SellerID = o.SellerID
	m.GoodID = o.GoodID
	m.Price = o.Price
	m.Status = int(o.Status)
}
