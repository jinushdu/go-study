//统一响应格式（后端接口规范）
package main

import(
	"github.com/gin-gonic/gin"
	
)

type Response struct{
	Code int  `json:"code"`
	Msg string `json:"msg"`
	Data interface{} `json:"data"`

}

func Success(c *gin.Context,data interface{}){
	c.JSON(200,Response{
		Code:200,
		Msg:"success",
		Data:data,
	})
}


func Fail(c *gin.Context,msg string){
	c.JSON(200,Response{
		Code:500,
		Msg:msg,
		Data:nil,

	})
}

func main(){
	r := gin.Default()

	r.GET("/success",func(c *gin.Context){
		Success(c,gin.H{"name":"小王"})
	})
	r.GET("/fail",func(c *gin.Context){
		Fail(c,"用户名或密码错误")
	})
	r.Run(":8080")
}

