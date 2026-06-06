// @title 校园二手交易平台API
// @version 1.0
// @description 校园二手交易平台后端接口文档
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// 程序入口3
package main

import (
	"campus-market/config"
	"campus-market/controller"
	"campus-market/middleware"

	_ "campus-market/docs" // Swagger 生成的文档包

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// setupRouter 创建并配置 Gin 路由引擎（提取为独立函数，便于测试）
func setupRouter() *gin.Engine {
	r := gin.New()

	// 全局中间件：日志 + 自定义全局异常处理
	r.Use(gin.Logger())
	r.Use(middleware.Recovery())
	r.Use(middleware.Cors())
    r.Use(middleware.RateLimit())
	
	r.Static("/uploads","./uploads")

	// ========== Swagger 文档路由 ==========
	// 访问 http://localhost:8080/swagger/index.html 查看 API 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 公开接口
	public := r.Group("/api")
	{
		public.POST("/register", controller.Register)
		public.POST("/login", controller.Login)
		// 商品列表和详情是公开接口，任何人都能访问
		public.GET("/goods", controller.GetGoodsList)
			// 搜索接口（必须在 :id 之前）
			public.GET("/goods/search", controller.SearchGoods)
			public.GET("/goods/:id", controller.GetGoodDetail)
	}

	// 需要认证的接口
	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware())
	{
		auth.GET("/user/info", controller.GetUserInfo)
		// 发布、更新、删除商品需要登录
		auth.POST("/goods", controller.PublishGood)
		auth.PUT("/goods/:id", controller.UpdateGood)
		auth.DELETE("/goods/:id", controller.DeleteGood)

		// 订单接口
		auth.POST("/orders", controller.CreateOrder)
		auth.GET("/orders", controller.GetMyOrders)
		auth.GET("/orders/:id", controller.GetOrderDetail)
		auth.PUT("/orders/:id/confirm", controller.ConfirmOrder)
		auth.PUT("/orders/:id/cancel", controller.CancelOrder)

		auth.POST("/upload/image",controller.UploadImage)
	}

	return r
}

func main() {
	// 加载配置文件
	if err := config.LoadConfig("config.yaml"); err != nil {
		panic("加载配置文件失败: " + err.Error())
	}

	// 设置 Gin 运行模式
	gin.SetMode(config.AppConfig.Server.Mode)

	// 初始化数据库和Redis
	config.InitDB()
	config.InitRedis()

	r := setupRouter()

	// 启动服务器
	r.Run(config.AppConfig.Server.Port)
}
