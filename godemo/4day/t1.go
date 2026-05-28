// gin中间件:统一打印请求日志
package main

import (
	"fmt"
	"time"
	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		fmt.Printf("请求:%s %s 耗时: %v\n", c.Request.Method, c.Request.URL, time.Since(start))

	}
}

func main() {
	r := gin.Default()
	r.Use(Logger())

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "hello"})
	})

	r.Run(":8080")
}
