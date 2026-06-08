// 商品接口处理器
package v1

import (
	"campus-market-ddd/internal/application"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

// GoodHandler 商品接口处理器
type GoodHandler struct {
	goodUC *application.GoodUsecase
}

func NewGoodHandler(goodUC *application.GoodUsecase) *GoodHandler {
	return &GoodHandler{goodUC: goodUC}
}

// Publish 发布商品
// @Summary      发布商品
// @Description  发布一个新的二手商品（需要登录），自动设置发布者为当前用户
// @Tags         商品模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      PublishGoodReq  true  "商品信息"
// @Success      200   {object}  response.Response  "发布成功"
// @Failure      200   {object}  response.Response  "参数错误/发布失败"
// @Router       /api/v1/goods [post]
func (h *GoodHandler) Publish(c *gin.Context) {
	var req PublishGoodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	userID := c.GetUint("user_id")

	good, err := h.goodUC.Publish(c.Request.Context(), userID, req.Title, req.Description, req.Price)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, good)
}

// GetList 获取商品列表
// @Summary      获取商品列表
// @Description  分页获取所有在售商品（公开接口，无需登录）
// @Tags         商品模块
// @Accept       json
// @Produce      json
// @Param        page       query     int  false  "页码"         default(1)
// @Param        page_size  query     int  false  "每页条数"     default(10)
// @Success      200        {object}  response.Response  "商品列表"
// @Failure      200        {object}  response.Response  "获取失败"
// @Router       /api/v1/goods [get]
func (h *GoodHandler) GetList(c *gin.Context) {
	var query GoodListQuery
	query.Page = 1
	query.PageSize = 10
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	result, err := h.goodUC.ListOnSale(c.Request.Context(), query.Page, query.PageSize)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, result)
}

// GetDetail 获取商品详情
// @Summary      获取商品详情
// @Description  根据商品ID获取单个商品的详细信息，含 Redis 缓存加速（公开接口）
// @Tags         商品模块
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "商品ID"
// @Success      200  {object}  response.Response  "商品详情"
// @Failure      200  {object}  response.Response  "商品不存在"
// @Router       /api/v1/goods/{id} [get]
func (h *GoodHandler) GetDetail(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Fail(c, "参数错误")
		return
	}

	good, err := h.goodUC.GetDetail(c.Request.Context(), id)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, good)
}

// Update 更新商品
// @Summary      更新商品
// @Description  更新自己发布的商品信息（需要登录，只能修改自己的商品）
// @Tags         商品模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      int            true  "商品ID"
// @Param        body  body      UpdateGoodReq  true  "更新信息"
// @Success      200   {object}  response.Response  "更新成功"
// @Failure      200   {object}  response.Response  "参数错误/无权修改"
// @Router       /api/v1/goods/{id} [put]
func (h *GoodHandler) Update(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Fail(c, "参数错误")
		return
	}

	var req UpdateGoodReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	userID := c.GetUint("user_id")

	good, err := h.goodUC.Update(c.Request.Context(), userID, id, req.Title, req.Description, req.Price)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, good)
}

// Delete 删除商品
// @Summary      删除商品
// @Description  删除自己发布的商品（需要登录，只能删除自己的商品）
// @Tags         商品模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      int  true  "商品ID"
// @Success      200  {object}  response.Response  "删除成功"
// @Failure      200  {object}  response.Response  "参数错误/删除失败"
// @Router       /api/v1/goods/{id} [delete]
func (h *GoodHandler) Delete(c *gin.Context) {
	id, err := parseUintParam(c, "id")
	if err != nil {
		response.Fail(c, "参数错误")
		return
	}

	userID := c.GetUint("user_id")

	if err := h.goodUC.Delete(c.Request.Context(), userID, id); err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, "删除成功")
}

// Search 搜索商品
// @Summary      搜索商品
// @Description  按标题关键词模糊搜索在售商品（公开接口）
// @Tags         商品模块
// @Accept       json
// @Produce      json
// @Param        keyword    query     string  true   "搜索关键词"
// @Param        page       query     int     false  "页码"         default(1)
// @Param        page_size  query     int     false  "每页条数"     default(10)
// @Success      200        {object}  response.Response  "搜索结果"
// @Failure      200        {object}  response.Response  "搜索失败"
// @Router       /api/v1/goods/search [get]
func (h *GoodHandler) Search(c *gin.Context) {
	var query SearchGoodQuery
	query.Page = 1
	query.PageSize = 10
	if err := c.ShouldBindQuery(&query); err != nil {
		response.Fail(c, "参数错误: "+err.Error())
		return
	}

	result, err := h.goodUC.Search(c.Request.Context(), query.Keyword, query.Page, query.PageSize)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, result)
}
