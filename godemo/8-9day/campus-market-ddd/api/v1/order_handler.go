// 订单接口处理器
package v1

import (
	"campus-market-ddd/internal/application"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

// OrderHandler 订单接口处理器
type OrderHandler struct {
	orderUC *application.OrderUsecase
}

func NewOrderHandler(orderUC *application.OrderUsecase) *OrderHandler {
	return &OrderHandler{orderUC: orderUC}
}

// Create 创建订单
// @Summary      创建订单
// @Description  买家下单购买商品（需要登录），事务保证原子性：创建订单同时更新商品状态
// @Tags         订单模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      CreateOrderReq  true  "商品ID"
// @Success      200   {object}  response.Response  "订单创建成功"
// @Failure      200   {object}  response.Response  "参数错误/商品不存在/不能购买自己的商品"
// @Router       /api/v1/orders [post]
func (h *OrderHandler) Create(c *gin.Context) {
	var req CreateOrderReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	buyerID := c.GetUint("user_id")

	order, err := h.orderUC.CreateOrder(c.Request.Context(), buyerID, req.GoodID)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, order)
}

// GetMyOrders 获取我的订单
// @Summary      获取我的订单
// @Description  获取当前用户作为买家和卖家的所有订单（需要登录）
// @Tags         订单模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response  "我的订单列表"
// @Failure      200  {object}  response.Response  "查询失败"
// @Router       /api/v1/orders [get]
func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userID := c.GetUint("user_id")

	result, err := h.orderUC.GetMyOrders(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, result)
}

// GetDetail 获取订单详情
// @Summary      获取订单详情
// @Description  根据订单ID获取订单详情（需要登录，只能查看自己的订单）
// @Tags         订单模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response  "订单详情"
// @Failure      200  {object}  response.Response  "订单不存在/无权查看"
// @Router       /api/v1/orders/{id} [get]
func (h *OrderHandler) GetDetail(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Fail(c, "参数错误")
		return
	}

	userID := c.GetUint("user_id")

	order, err := h.orderUC.GetOrderDetail(c.Request.Context(), id, userID)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, order)
}

// Confirm 确认收货
// @Summary      确认收货
// @Description  买家确认收货，将订单状态改为已完成（需要登录，只能操作自己的订单）
// @Tags         订单模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response  "确认成功"
// @Failure      200  {object}  response.Response  "参数错误/无权操作/状态错误"
// @Router       /api/v1/orders/{id}/confirm [put]
func (h *OrderHandler) Confirm(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Fail(c, "参数错误")
		return
	}

	userID := c.GetUint("user_id")

	if err := h.orderUC.ConfirmOrder(c.Request.Context(), id, userID); err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, "订单已确认完成")
}

// Cancel 取消订单
// @Summary      取消订单
// @Description  买家取消待确认的订单，同时恢复商品为在售状态（需要登录，事务保证原子性）
// @Tags         订单模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "订单ID"
// @Success      200  {object}  response.Response  "订单已取消"
// @Failure      200  {object}  response.Response  "参数错误/无权操作/状态错误"
// @Router       /api/v1/orders/{id}/cancel [put]
func (h *OrderHandler) Cancel(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Fail(c, "参数错误")
		return
	}

	userID := c.GetUint("user_id")

	if err := h.orderUC.CancelOrder(c.Request.Context(), id, userID); err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, "订单已取消")
}
