//JWT认证中间件
package middleware

import (
	"campus-market/utils"
	"github.com/gin-gonic/gin"
	"strings"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			utils.Fail(c, "未登录或token格式错误")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := utils.ParseToken(tokenStr)
		if err != nil {
			utils.Fail(c, "token无效或已过期")
			c.Abort()
			return
		}

		//将用户ID存入上下文
		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
