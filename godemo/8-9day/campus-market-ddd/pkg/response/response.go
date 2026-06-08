// 统一响应格式
package response

import (
	"github.com/gin-gonic/gin"
	"github.com/microcosm-cc/bluemonday"
	"net/http"
)

type Response struct {
	Code int         `json:"code"` // 0=成功, 1=失败
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

func Fail(c *gin.Context, msg string) {
	c.JSON(http.StatusOK, Response{Code: 1, Msg: msg})
}

func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{Code: 0, Msg: "success", Data: data})
}

// XSSFilter XSS 过滤
func XSSFilter(s string) string {
	return bluemonday.UGCPolicy().Sanitize(s)
}
