//订单业务逻辑层
package service

import(
	"campus-market/config"
	"campus-market/model"
	"errors"
	"fmt"
	"github.com/google/uuid"
)

//GenerateOrderNo生成唯一订单号
func GenerateOrderNo() string{
	//使用uuid生成订单号,保证唯一性
	return fmt.Sprintf("ORD%s", uuid.New().String()[:16])

}

//CreateOreder创建订单（带事务）
func CreateOrder(buyerID uint,goodID uint)(*model.Order, error){
	//开启事务
	tx := config.DB.Begin()
	if tx.Error != nil{
		return nil,tx.Error
	}

	defer func(){
		if r := recover();r != nil{
			tx.Rollback()
		}
	}()

	//1.查询商品信息
	var good model.Good
	if err := tx.First(&good,goodID).Error;err !=nil{
		tx.Rollback()
		return nil, errors.New("商品不存在")
	}

	//2.校验商品状态:必须是在售状态
	if good.Status != 1{
		tx.Rollback()
		return nil,errors.New("商品已售出或已下架")
	}

	//3.校验不能购买自己的商品 
	if good.UserID == buyerID {
		tx.Rollback()
		return nil,errors.New("不能购买自己发布的商品")
	}
     
	//4.创建订单
	order := &model.Order{
		OrderNo: GenerateOrderNo(),
		BuyerID: buyerID,
		SellerID: good.UserID,
		GoodID: goodID,
		Price: good.Price,
		Status: 1,
	}
	if err := tx.Create(order).Error;err != nil{
		tx.Rollback()
		return nil,errors.New("创建订单失败")

	}

	//5更新商品状态
	if err := tx.Model(&good).Update("status",2).Error;err != nil{
		tx.Rollback()
		return nil,errors.New("更新商品状态失败")
	}

	//6.提交事务
	if err := tx.Commit().Error; err != nil {
		return nil, errors.New("提交事务失败")
	}

	// 7. 删除商品Redis缓存（MySQL中商品状态已变，缓存已过时）
	InvalidateGoodCache(goodID)

	return order, nil
}

//GetOrderByID根据ID查询订单
func GetOrderByID(id uint)(*model.Order,error){
	var order model.Order
	err := config.DB.First(&order,id).Error
	return &order,err

}

//GetBuyerOrders查询买家的所有订单
func GetBuyerOrders(buyerID uint)([]model.Order,error){
	var orders []model.Order
	err := config.DB.Where("buyer_id = ?",buyerID).Find(&orders).Error
	return orders,err
}

//用GetSellerOrders查询卖家的所有订单
func GetSellerOrders(sellerID uint)([]model.Order,error){
	var orders []model.Order
	err := config.DB.Where("seller_id = ?",sellerID).Find(&orders).Error
	return orders,err
}

//UpdateOrderStatus更新订单状态
func UpdataOrderStatus(orderID uint,status int)error{
	return config.DB.Model(&model.Order{}).Where("id = ?",orderID).Update("status",status).Error
}


