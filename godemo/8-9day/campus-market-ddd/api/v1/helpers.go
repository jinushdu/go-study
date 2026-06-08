// 接口层辅助函数
package v1

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

// parseUintParam 从路径参数中解析 uint
func parseUintParam(c *gin.Context, name string) (uint, error) {
	val, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		return 0, err
	}
	return uint(val), nil
}
