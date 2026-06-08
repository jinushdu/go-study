// JWT 认证中间件
package middleware

import (
	"campus-market-ddd/pkg/jwt"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
	"strings"
)

// JWT 认证中间件工厂（依赖注入 jwt.Service）
func AuthMiddleware(jwtSvc *jwt.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Fail(c, "未登录或token格式错误")
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtSvc.ParseToken(tokenStr)
		if err != nil {
			response.Fail(c, "token无效或已过期")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Next()
	}
}
