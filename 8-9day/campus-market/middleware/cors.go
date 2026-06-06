//配置跨域中间件（解决前端上传跨域问题）
package middleware

import(
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
)

//Cors跨域中间件
func Cors() gin.HandlerFunc{
	return cors.New(cors.Config{
		AllowOrigins:   []string{"*"},
		AllowMethods:   []string{"GET","POST","PUT","DELETE","OPTIONS"},
		AllowHeaders:   []string{"Origin","Content-Type","Authoriztion"},
		ExposeHeaders:  []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:         12 * time.Hour,

	})
}