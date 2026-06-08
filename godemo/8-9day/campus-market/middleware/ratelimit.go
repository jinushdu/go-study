// 接口限流中间件
package middleware

import (
	"campus-market/config"
	"campus-market/utils"

	"github.com/gin-gonic/gin"
	"github.com/juju/ratelimit"
)

// getLimiter 从配置读取令牌桶参数，创建限流器
func getLimiter() *ratelimit.Bucket {
	rate := config.AppConfig.RateLimit.Rate
	capacity := config.AppConfig.RateLimit.Capacity
	if rate <= 0 {
		rate = 100 // 兜底默认值
	}
	if capacity <= 0 {
		capacity = 100
	}
	return ratelimit.NewBucketWithRate(rate, capacity)
}

// RateLimit 限流中间件
func RateLimit() gin.HandlerFunc {
	limiter := getLimiter()
	return func(c *gin.Context) {
		if limiter.TakeAvailable(1) == 0 {
			utils.Fail(c, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}
