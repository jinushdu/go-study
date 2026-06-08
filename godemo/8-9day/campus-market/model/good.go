//商品模型定义
//对应数据库goods表，定义商品的数据结构，Gorm 会自动映射数据库字段。
package model

import "gorm.io/gorm"

//Good商品模型，对应数据库goods表
type Good struct{
	gorm.Model
	UserID       uint    `gorm:"not null"`
	Title        string  `gorm:"not null"`
	Description  string 
	Price        float64 `gorm:"not null"`
	Status       int     `gorm:"default:1"`
}

