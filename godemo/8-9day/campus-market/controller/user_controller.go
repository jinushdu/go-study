// 用户接口
package controller

import (
	"campus-market/model"
	"campus-market/pkg/logger"
	"campus-market/service"
	"campus-market/utils"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

// Register 用户注册
// @Summary 用户注册
// @Description 新用户注册
// @Tags 用户模块
// @Accept json
// @Produce json
// @Param user body model.User true "用户信息"
// @Success 200 {object} utils.Response
// @Router /register [post]
func Register(c *gin.Context) {
	var user model.User
	if err := c.ShouldBindJSON(&user); err != nil {
		utils.Fail(c, "参数错误")
		return
	}

	// 检查用户名是否存在
	_, err := service.GetUserByUsername(user.Username)
	if err == nil {
		utils.Fail(c, "用户名已存在")
		return
	}

	//加密密码
	hashedPassword,err := utils.HashPassword(user.Password)
    if err != nil{
		utils.Fail(c,"加密失败")
		return
	}
	user.Password = hashedPassword

	// 创建用户
	if err := service.CreateUser(&user); err != nil {
		logger.Error("用户注册失败", zap.String("username", user.Username), zap.Error(err))
		utils.Fail(c, "注册失败")
		return
	}

	logger.Info("用户注册成功", zap.String("username", user.Username))
	utils.Success(c, "注册成功")
}

// @Summary 用户登录
// @Description 用户登录获取token
// @Tags 用户模块
// @Accept json
// @Produce json
// @Param user body model.User true "登录信息"
// @Success 200 {object} utils.Response
// @Router /login [post]
// 用户登录
func Login(c *gin.Context) {
	var req model.User
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.Fail(c, "参数错误")
		return
	}

	user, err := service.GetUserByUsername(req.Username)
	if err != nil || !utils.CheckPassword(req.Password,user.Password){
		logger.Error("用户登录失败", zap.String("username", req.Username), zap.String("reason", "用户名或密码错误"))
		utils.Fail(c, "用户名或密码错误")
		return
	}

	// 生成JWT令牌
	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		logger.Error("用户登录失败", zap.String("username", req.Username), zap.Error(err))
		utils.Fail(c, "登录失败")
		return
	}

	logger.Info("用户登录成功", zap.String("username", user.Username))
	utils.Success(c, gin.H{
		"token":    token,
		"user_id":  user.ID,
		"username": user.Username,
	})
}


// @Summary 获取用户信息
// @Description 获取当前登录用户的信息
// @Tags 用户模块
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Router /user/info [get]
// 获取用户信息
func GetUserInfo(c *gin.Context) {
	userID, _ := c.Get("user_id")
	user, err := service.GetUserByID(userID.(uint))
	if err != nil {
		utils.Fail(c, "获取用户信息失败")
		return
	}

	utils.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
		"phone":    user.Phone,
	})
}
