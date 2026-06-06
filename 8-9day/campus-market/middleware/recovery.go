//全局异常处理中间件
package middleware

import (
	"campus-market/utils"
	"fmt"
	"github.com/gin-gonic/gin"
)

// Recovery 全局异常处理中间件
// 捕获任意 goroutine panic，防止服务崩溃，返回统一错误响应
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 使用 %v 安全格式化任意类型的 panic 值（string、error、int 等），避免类型断言导致二次 panic
				gin.DefaultErrorWriter.Write([]byte(fmt.Sprintf("[recovery] panic recovered: %v\n", err)))
				// 返回统一错误响应（Fail 已写入 JSON 响应，直接 Abort 即可）
				utils.Fail(c, "服务器内部错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}