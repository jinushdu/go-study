// 图片上传接口
package controller

import (
	"campus-market/utils"
	"github.com/gin-gonic/gin"
	"path/filepath"
	"time"
)

// UploadImage 上传图片接口
// @Summary 上传图片
// @Description 上传商品图片
// @Tags 工具模块
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param image formData file true "图片文件"
// @Success 200 {object} utils.Response
// @Router /upload/image [post]
func UploadImage(c *gin.Context){
	//获取上传的文件
	file, err := c.FormFile("image")
	if err != nil{
		utils.Fail(c,"获取文件失败")
		return
	}

	//校验文件大小
	if file.Size > 5*1024*1024{
		utils.Fail(c,"文件大小不能超过5MB")
		return
	}

	//校验文件类型
	ext := filepath.Ext(file.Filename)
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".gif"{
		utils.Fail(c,"只支持jpg、jpeg、png、gif格式的图片")
		return
	}

	//生成新的文件名（时间戳+原扩展名）
	filename := time.Now().Format("20060102150405") + ext
	// 保存路径（与 main.go 中 r.Static("/uploads", "./uploads") 保持一致）
	dst := "./uploads/" + filename

	// 保存文件
	if err := c.SaveUploadedFile(file, dst); err != nil {
		utils.Fail(c, "保存文件失败")
		return
	}

	//返回图片访问URL
	url := "http://localhost:8080/uploads/" + filename
	utils.Success(c,gin.H{"url":url})
}