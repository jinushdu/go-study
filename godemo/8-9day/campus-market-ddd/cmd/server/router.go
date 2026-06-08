// 路由注册
// @title           校园二手交易平台 API（DDD 架构）
// @version         2.0
// @description     基于 DDD 四层架构的校园二手交易平台后端接口
// @host            localhost:8088
// @BasePath        /
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 输入 Bearer {token}
package main

import (
	v1 "campus-market-ddd/api/v1"
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/jwt"
	"campus-market-ddd/pkg/middleware"
	"net/http"

	_ "campus-market-ddd/docs" // Swagger 生成的文档包
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// NewRouter 创建并配置路由引擎（所有依赖通过参数注入）
func NewRouter(
	cfg *config.Config,
	jwtSvc *jwt.Service,
	userHandler *v1.UserHandler,
	goodHandler *v1.GoodHandler,
	orderHandler *v1.OrderHandler,
	uploadHandler *v1.UploadHandler,
) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)

	r := gin.New()

	// ========== 全局中间件 ==========
	r.Use(gin.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.Cors())
	r.Use(middleware.RateLimit(cfg))

	// 静态文件
	r.Static("/uploads", "./uploads")

	// 根路径 → Swagger 文档
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Swagger 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ========== API v1 路由 ==========
	apiV1 := r.Group("/api/v1")

	// 公开接口
	{
		apiV1.POST("/register", userHandler.Register)
		apiV1.POST("/login", userHandler.Login)
		apiV1.GET("/goods", goodHandler.GetList)
		apiV1.GET("/goods/search", goodHandler.Search)
		apiV1.GET("/goods/:id", goodHandler.GetDetail)
	}

	// 需要认证的接口
	auth := apiV1.Group("")
	auth.Use(middleware.AuthMiddleware(jwtSvc))
	{
		auth.GET("/user/info", userHandler.GetUserInfo)

		auth.POST("/goods", goodHandler.Publish)
		auth.PUT("/goods/:id", goodHandler.Update)
		auth.DELETE("/goods/:id", goodHandler.Delete)

		auth.POST("/orders", orderHandler.Create)
		auth.GET("/orders", orderHandler.GetMyOrders)
		auth.GET("/orders/:id", orderHandler.GetDetail)
		auth.PUT("/orders/:id/confirm", orderHandler.Confirm)
		auth.PUT("/orders/:id/cancel", orderHandler.Cancel)

		auth.POST("/upload/image", uploadHandler.UploadImage)
	}

	return r
}
