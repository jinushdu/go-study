//go:build ignore

package main

import (
	"github.com/gin-gonic/gin"
)



func main() {
	r := gin.Default()


	// 路由参数
	r.GET("/user/:id", func(c *gin.Context) {
		id := c.Param("id")
		c.JSON(200, gin.H{"user_id": id})
	})

	// 查询参数
	r.GET("/search", func(c *gin.Context) {
		keyword := c.Query("keyword")
		c.JSON(200, gin.H{"keyword": keyword})
	})

	// POST JSON 参数
	type LoginRequest struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	r.POST("/login", func(c *gin.Context) {
		var req LoginRequest
		c.ShouldBindJSON(&req)
		c.JSON(200, gin.H{
			"username": req.Username,
			"password": req.Password,
		})
	})

	r.Run(":8080")
}
