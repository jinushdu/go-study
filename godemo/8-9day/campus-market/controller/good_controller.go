//商品接口层
//处理HTTP请求,接收参数，调用service层,返回统一响应
package controller

import(
	"campus-market/model"
	"campus-market/pkg/logger"
	"campus-market/service"
	"campus-market/utils"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
	"strconv"
)

// @Summary 发布商品
// @Description 发布一个新的二手商品（需要登录）
// @Tags 商品模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param good body model.Good true "商品信息"
// @Success 200 {object} utils.Response{data=model.Good} "发布成功"
// @Failure 200 {object} utils.Response "参数错误/发布失败"
// @Router /goods [post]
//PublishGood发布商品接口（需要登陆）
func PublishGood(c *gin.Context){
	//1.绑定请求参数到Good结构体
	var good model.Good
	if err := c.ShouldBindJSON(&good); err != nil{
		utils.Fail(c,"参数错误")
		return
	}

	// XSS过滤
	good.Title = utils.XSSFilter(good.Title)
	good.Description = utils.XSSFilter(good.Description)

	//2.从上下文获取当前登陆用户ID（中间件中设置的）
	userID, _ := c.Get("user_id")
	//3。设置商品发布者为当前登陆用户,防止用户伪造发布者ID
	good.UserID = userID.(uint)

	//4.调用service层创建商品
	if err := service.CreateGood(&good); err != nil{
		logger.Error("发布商品失败", zap.String("title", good.Title), zap.Uint("user_id", userID.(uint)), zap.Error(err))
		utils.Fail(c, "发布商品失败")
		return
	}

	logger.Info("商品发布成功", zap.String("title", good.Title), zap.Uint("user_id", userID.(uint)))
	//5.返回创建成功的商品信息
	utils.Success(c,good)
}

// @Summary 获取商品列表
// @Description 分页获取所有在售商品（公开接口）
// @Tags 商品模块
// @Accept json
// @Produce json
// @Param page query int false "页码" default(1)
// @Param page_size query int false "每页条数" default(1)
// @Success 200 {object} utils.Response "商品列表"
// @Router /goods [get]
//GetGoodsList获取商品列表接口(公开，不需要登陆)
func GetGoodsList(c *gin.Context){
	//1.从URL查询参数获取页码和每页条数,设置默认值
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size","10"))

	//2.调用service层分页查询
	goods,total,err := service.GetGoodsList(page,pageSize)
	if err != nil{
		utils.Fail(c,"获取商品列表失败")
		return
	}

	//3.返回列表数据和总数
	utils.Success(c,gin.H{
		"list": goods,
		"total": total,
		"page": page,
	})
}

// @Summary 获取商品详情
// @Description 根据商品ID获取单个商品的详细信息（公开接口）
// @Tags 商品模块
// @Accept json
// @Produce json
// @Param id path int true "商品ID"
// @Success 200 {object} utils.Response{data=model.Good} "商品详情"
// @Failure 200 {object} utils.Response "商品不存在"
// @Router /goods/{id} [get]
//GetGoodDetail获取单个商品详情接口(公开，不需要登陆)
func GetGoodDetail(c *gin.Context){
	//1.获取商品ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil{
		utils.Fail(c,"参数错误")
		return
	}


	//2.调用service层查询商品
	good, err := service.GetGoodByID(uint(id))
	if err != nil{
		utils.Fail(c,"商品不存在")
		return
	}

	//3.返回商品详情
	utils.Success(c, good)
}

// @Summary 更新商品
// @Description 更新自己发布的商品信息（需要登录，只能修改自己的商品）
// @Tags 商品模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "商品ID"
// @Param good body model.Good true "更新信息"
// @Success 200 {object} utils.Response{data=model.Good} "更新成功"
// @Failure 200 {object} utils.Response "参数错误/无权修改"
// @Router /goods/{id} [put]
//UpdateGood更新商品接口(需要登陆，只能更新自己的商品)
func UpdateGood(c *gin.Context){
	//1.获取商品ID
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil{
		utils.Fail(c,"参数错误")
		return
	}

    //2.获取当前登陆用户ID
	userID, _ := c.Get("user_id")
	//3.先查询商品，验证是否是当前用户发布的
	good,err := service.GetGoodByID(uint(id))
	if err != nil || good.UserID != userID.(uint){
		utils.Fail(c,"商品不存在或无权修改")
		return
	}
	//4.绑定更新参数
	var req model.Good
	if err := c.ShouldBindJSON(&req); err != nil{
		utils.Fail(c,"参数错误")
		return
	}
	// XSS过滤
	req.Title = utils.XSSFilter(req.Title)
	req.Description = utils.XSSFilter(req.Description)
	//5.更新允许修改的字段（只更新标题，描述，价格，防止修改发布者和状态）
	good.Title = req.Title
	good.Description = req.Description
	good.Price = req.Price

	//6.调用service层更新
	if err := service.UpdateGood(good); err != nil{
		logger.Error("更新商品失败", zap.Uint("good_id", good.ID), zap.Error(err))
		utils.Fail(c,"更新商品失败")
		return
	}

	logger.Info("商品更新成功", zap.Uint("good_id", good.ID), zap.Uint("user_id", userID.(uint)))
	utils.Success(c,good)

}

// @Summary 删除商品
// @Description 删除自己发布的商品（需要登录）
// @Tags 商品模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "商品ID"
// @Success 200 {object} utils.Response "删除成功"
// @Failure 200 {object} utils.Response "参数错误/删除失败"
// @Router /goods/{id} [delete]
//DeleteGood删除商品接口（需要登陆）
func DeleteGood(c *gin.Context){
	//1.获取商品ID
	idStr := c.Param("id")
	id,err := strconv.Atoi(idStr)
	if err != nil{
		utils.Fail(c,"参数错误")
		return
	}
	//2.获取当前登陆用户ID
	userID, _ := c.Get("user_id")
	//3.调用service层删除（内部会验证用户权限）
	if err := service.DeleteGood(uint(id),userID.(uint)); err != nil{
		logger.Error("删除商品失败", zap.Int("good_id", id), zap.Uint("user_id", userID.(uint)), zap.Error(err))
		utils.Fail(c,"删除商品失败")
		return
	}

	logger.Info("商品删除成功", zap.Int("good_id", id), zap.Uint("user_id", userID.(uint)))
	utils.Success(c,"删除成功")
}

//SearchGoods搜索商品
//@Summary 搜索商品
//@Description 按标题模糊搜索商品
//@Tags 商品模块
//@Accept json
//@Produce json
//@Param keyword query string true "搜索关键词"
//@Param page query int false "页码" default(1)
//@Param page_size query int false "每页条数" default(10)
//@Success 200 {object} utils.Response
//@Router /goods/search [get]
func SearchGoods(c *gin.Context){
	keyword := c.Query("keyword")
	if keyword == ""{
		utils.Fail(c,"搜索关键词不能为空")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page","1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size","10"))

	goods, total, err := service.SearchGoods(keyword,page, pageSize)
	if err != nil{
		utils.Fail(c, "搜索失败")
		return
	}

	utils.Success(c,gin.H{
		"list": goods,
		"total": total,
		"page": page,
	})
}
