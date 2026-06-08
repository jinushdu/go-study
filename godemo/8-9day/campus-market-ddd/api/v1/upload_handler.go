// 文件上传接口处理器
package v1

import (
	"campus-market-ddd/pkg/response"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

// UploadHandler 上传接口处理器
type UploadHandler struct{}

func NewUploadHandler() *UploadHandler {
	return &UploadHandler{}
}

// UploadImage 上传图片
// @Summary      上传图片
// @Description  上传商品图片（需要登录），支持 jpg/jpeg/png/gif 格式，最大 5MB
// @Tags         工具模块
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        image  formData  file  true  "图片文件"
// @Success      200    {object}  response.Response  "上传成功，返回图片URL"
// @Failure      200    {object}  response.Response  "文件格式或大小错误"
// @Router       /api/v1/upload/image [post]
func (h *UploadHandler) UploadImage(c *gin.Context) {
	file, err := c.FormFile("image")
	if err != nil {
		response.Fail(c, "获取文件失败")
		return
	}

	if file.Size > 5*1024*1024 {
		response.Fail(c, "文件大小不能超过5MB")
		return
	}

	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif" {
		response.Fail(c, "只支持jpg、jpeg、png、gif格式的图片")
		return
	}

	filename := time.Now().Format("20060102150405") + ext
	dst := "./uploads/" + filename

	if err := c.SaveUploadedFile(file, dst); err != nil {
		response.Fail(c, "保存文件失败")
		return
	}

	url := "http://localhost:8080/uploads/" + filename
	response.Success(c, gin.H{"url": url})
}
