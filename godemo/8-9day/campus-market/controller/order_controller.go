// 订单接口层
package controller

import (
	"campus-market/config"
	"campus-market/model"
	"campus-market/pkg/logger"
	"campus-market/service"
	"campus-market/utils"
	"strconv"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// @Summary 创建订单
// @Description 买家下单购买商品（需要登录）
// @Tags 订单模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param req body object{good_id=int} true "商品ID"
// @Success 200 {object} utils.Response{data=model.Order} "订单创建成功"
// @Failure 200 {object} utils.Response "参数错误/创建失败"
// @Router /orders [post]
//CreateOrder创建订单接口
func CreateOrder(c *gin.Context){
	//1.获取当前登陆用户ID
	buyerID, _ := c.Get("user_id")

	//2.获取商品ID参数
	var req struct{
		GoodID uint `json:"good_id"`
    }
	if err := c.ShouldBindJSON(&req);err != nil{
		utils.Fail(c,"参数错误")
		return
	}

	//3.调用service层创建订单
	order,err := service.CreateOrder(buyerID.(uint),req.GoodID)
	if err != nil{
		logger.Error("创建订单失败", zap.Uint("buyer_id", buyerID.(uint)), zap.Uint("good_id", req.GoodID), zap.Error(err))
		utils.Fail(c, err.Error())
		return
	}

	logger.Info("创建订单成功", zap.String("order_no", order.OrderNo), zap.Uint("buyer_id", buyerID.(uint)))
	utils.Success(c,order)
}

// @Summary 获取订单详情
// @Description 根据订单ID获取订单详情（需要登录，只能查看自己的订单）
// @Tags 订单模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "订单ID"
// @Success 200 {object} utils.Response{data=model.Order} "订单详情"
// @Failure 200 {object} utils.Response "订单不存在/无权查看"
// @Router /orders/{id} [get]
//GetOrderDetail获取订单详情接口
func GetOrderDetail(c *gin.Context){
	//1.获取订单ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil{
		utils.Fail(c,"参数错误")
		return
	}

	//2.获取当前登陆用户ID
	userID, _ := c.Get("user_id")

	//3.查询订单
	order,err := service.GetOrderByID(uint(id))
	if err != nil{
		utils.Fail(c,"订单不存在")
		return
	}

	//4.权限校验：只能查看自己的订单
	if order.BuyerID != userID.(uint) && order.SellerID != userID.(uint){
		utils.Fail(c,"无权限查看订单")
		return

	}

	utils.Success(c,order)
}

// @Summary 获取我的订单列表
// @Description 获取当前用户作为买家和卖家的所有订单（需要登录）
// @Tags 订单模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response "我的订单列表（含buyer_orders和seller_orders）"
// @Router /orders [get]
//GetMyOrders获取我的订单接口
func GetMyOrders(c *gin.Context){
	userID, _ := c.Get("user_id")

	buyerOrders, _ := service.GetBuyerOrders(userID.(uint))
	sellerOrders,_ := service.GetSellerOrders(userID.(uint))

	utils.Success(c,gin.H{
		"buyer_orders": buyerOrders,
		"seller_orders": sellerOrders,
	})
}

// @Summary 确认订单完成
// @Description 买家确认收货，将订单状态改为已完成（需要登录）
// @Tags 订单模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "订单ID"
// @Success 200 {object} utils.Response "确认成功"
// @Failure 200 {object} utils.Response "参数错误/无权操作/状态错误"
// @Router /orders/{id}/confirm [put]
//ConfirmOrder确认订单完成接口
func ConfirmOrder(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil{
		utils.Fail(c,"参数错误")
		return
	}

	userID,_ := c.Get("user_id")

	order,err := service.GetOrderByID(uint(id))
	if err != nil {
		utils.Fail(c,"订单不存在")
		return
	}

	if order.BuyerID != userID.(uint){
		utils.Fail(c,"无权限操作该订单")
		return
	}

	if order.Status != 1{
		utils.Fail(c,"订单状态错误")
		return
	}

	if err := service.UpdataOrderStatus(uint(id), 2); err != nil {
		logger.Error("确认订单失败", zap.Int("order_id", id), zap.Error(err))
		utils.Fail(c, "确认订单失败")
		return
	}

	logger.Info("订单确认完成", zap.Int("order_id", id), zap.Uint("user_id", userID.(uint)))
	utils.Success(c, "订单已确认完成")
}

// @Summary 取消订单
// @Description 买家取消待确认的订单，同时恢复商品为在售状态（需要登录）
// @Tags 订单模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "订单ID"
// @Success 200 {object} utils.Response "订单已取消"
// @Failure 200 {object} utils.Response "参数错误/无权操作/状态错误"
// @Router /orders/{id}/cancel [put]
// CancelOrder 取消订单接口
func CancelOrder(c *gin.Context) {
	// 1. 获取订单ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		utils.Fail(c, "参数错误")
		return
	}

	userID, _ := c.Get("user_id")

	// 3. 查询订单
	order, err := service.GetOrderByID(uint(id))
	if err != nil {
		utils.Fail(c, "订单不存在")
		return
	}

	// 4. 权限校验：只有买家才能取消订单
	if order.BuyerID != userID.(uint) {
		utils.Fail(c, "无权限操作该订单")
		return
	}

	// 5. 校验订单状态：只能取消待确认的订单
	if order.Status != 1 {
		utils.Fail(c, "订单状态错误")
		return
	}


	tx := config.DB.Begin()
	if tx.Error != nil{
		logger.Error("取消订单失败", zap.Int("order_id", id), zap.Error(tx.Error))
		utils.Fail(c,"系统错误")
		return
	}

	if err := tx.Model(&model.Order{}).Where("id = ?",id).Update("status",3).Error;err!=nil{
		tx.Rollback()
		logger.Error("取消订单失败", zap.Int("order_id", id), zap.Error(err))
		utils.Fail(c,"取消订单失败")
		return
	}

	if err := tx.Model(&model.Good{}).Where("id = ?",order.GoodID).Update("status",1).Error;err!= nil{
		tx.Rollback()
		logger.Error("取消订单失败", zap.Int("order_id", id), zap.Error(err))
		utils.Fail(c, "取消订单失败")
		return
	}

	if err := tx.Commit().Error; err != nil {
		logger.Error("取消订单失败", zap.Int("order_id", id), zap.Error(err))
		utils.Fail(c, "取消订单失败")
		return
	}

	// 删除商品Redis缓存（商品状态已恢复为在售，缓存已过时）
	service.InvalidateGoodCache(order.GoodID)

	logger.Info("订单已取消", zap.Int("order_id", id), zap.Uint("user_id", userID.(uint)))
	utils.Success(c, "订单已取消")
}