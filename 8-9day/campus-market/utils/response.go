//通用响应工具
package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
	"net/http"
)

// Response 统一响应结构体（供 Swagger 文档引用）
type Response struct {
	Code int         `json:"code"` // 状态码：0=成功，1=失败
	Msg  string      `json:"msg"`  // 提示信息
	Data interface{} `json:"data"` // 返回数据
}

// Fail 返回失败响应
func Fail(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Response{
		Code: 1,
		Msg:  msg,
	})
}

// Success 返回成功响应
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

//XSSFilter XSS过滤
func XSSFilter(s string) string{
	p := bluemonday.UGCPolicy()
	return p.Sanitize(s)
}
