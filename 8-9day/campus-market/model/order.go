//订单模型定义
package model

import(
	"gorm.io/gorm"
)

type Order struct{
	gorm.Model
	OrderNo  string  `gorm:"unique;not null"`
	BuyerID  uint    `gorm:"not null"`
	SellerID uint    `gorm:"not null"`       
	GoodID   uint    `gorm:"not null"`      
	Price    float64 `gorm:"not null"`       
	Status   int     `gorm:"default:1"`
}