//接口限流
package middleware

import(
	"campus-market/utils"
	"github.com/gin-gonic/gin"
	"github.com/juju/ratelimit"
)

//全局限流器：每秒产生100个令牌,桶容量100
var limiter = ratelimit.NewBucketWithRate(100,100)

//RateLimit限流中间件
func RateLimit() gin.HandlerFunc{
	return func(c *gin.Context){
		if limiter.TakeAvailable(1) == 0{
			utils.Fail(c,"请求过于频繁，请稍后再试")
			c.Abort()
			return
		}

		c.Next()
	}
}