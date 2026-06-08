// 全局异常处理中间件
package middleware

import (
	"campus-market-ddd/pkg/logger"
	"campus-market-ddd/pkg/response"
	"go.uber.org/zap"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("panic recovered", zap.Any("error", err))
				response.Fail(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
