// 用户接口处理器
package v1

import (
	"campus-market-ddd/internal/application"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
)

// UserHandler 用户接口处理器
type UserHandler struct {
	userUC *application.UserUsecase
}

func NewUserHandler(userUC *application.UserUsecase) *UserHandler {
	return &UserHandler{userUC: userUC}
}

// Register 用户注册
// @Summary      用户注册
// @Description  创建新用户账号，用户名需唯一
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body  body      RegisterReq  true  "注册信息"
// @Success      200   {object}  response.Response  "注册成功"
// @Failure      200   {object}  response.Response  "参数错误/用户名已存在"
// @Router       /api/v1/register [post]
func (h *UserHandler) Register(c *gin.Context) {
	var req RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误: "+err.Error())
		return
	}

	user, err := h.userUC.Register(c.Request.Context(), req.Username, req.Password, req.Nickname, req.Phone)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
	})
}

// Login 用户登录
// @Summary      用户登录
// @Description  使用用户名和密码登录，返回 JWT Token
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Param        body  body      LoginReq  true  "登录信息"
// @Success      200   {object}  response.Response  "登录成功，返回Token"
// @Failure      200   {object}  response.Response  "用户名或密码错误"
// @Router       /api/v1/login [post]
func (h *UserHandler) Login(c *gin.Context) {
	var req LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, "参数错误")
		return
	}

	result, err := h.userUC.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, result)
}

// GetUserInfo 获取用户信息
// @Summary      获取用户信息
// @Description  获取当前登录用户的个人信息
// @Tags         用户模块
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  response.Response  "用户信息"
// @Failure      200  {object}  response.Response  "未登录/Token无效"
// @Router       /api/v1/user/info [get]
func (h *UserHandler) GetUserInfo(c *gin.Context) {
	userID := c.GetUint("user_id")

	user, err := h.userUC.GetUserInfo(c.Request.Context(), userID)
	if err != nil {
		response.Fail(c, err.Error())
		return
	}

	response.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
		"phone":    user.Phone,
	})
}
