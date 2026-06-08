//全局异常处理中间件
package middleware

import (
	"campus-market/pkg/logger"
	"campus-market/utils"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

// Recovery 全局异常处理中间件
// 捕获任意 goroutine panic，防止服务崩溃，返回统一错误响应
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("panic recovered", zap.Any("error", err))
				// 返回统一错误响应（Fail 已写入 JSON 响应，直接 Abort 即可）
				utils.Fail(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}