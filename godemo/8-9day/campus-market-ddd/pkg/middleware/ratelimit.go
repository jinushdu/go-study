// 接口限流中间件
package middleware

import (
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/response"

	"github.com/gin-gonic/gin"
	"github.com/juju/ratelimit"
)

// RateLimit 限流中间件工厂（依赖注入配置）
func RateLimit(cfg *config.Config) gin.HandlerFunc {
	rate := cfg.RateLimit.Rate
	capacity := cfg.RateLimit.Capacity
	if rate <= 0 {
		rate = 100
	}
	if capacity <= 0 {
		capacity = 100
	}

	limiter := ratelimit.NewBucketWithRate(rate, capacity)

	return func(c *gin.Context) {
		if limiter.TakeAvailable(1) == 0 {
			response.Fail(c, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
