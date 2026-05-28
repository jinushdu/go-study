//JWT认证示例，包含用户注册和登录接口，使用GORM连接MySQL数据库，并生成JWT令牌进行认证。

package main

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"time"
)

// 用户模型
type User struct {
	gorm.Model
	Username string `gorm:"unique"`
	Password string
}

// JWT密钥
var jwtSecret = []byte("my_secret_key")

// 生成JWT令牌
func GenerateToken(userID uint) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(), // 24小时过期
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func main() {
	// 连接数据库
	dsn := "root:root123@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败: " + err.Error())
	}

	// 自动创建表
	err = db.AutoMigrate(&User{})
	if err != nil {
		panic("建表失败: " + err.Error())
	}

	r := gin.Default()

	// 注册接口
	r.POST("/register", func(c *gin.Context) {
		var user User
		if err := c.ShouldBindJSON(&user); err != nil {
			Fail(c, "参数错误")
			return
		}
		db.Create(&user)
		Success(c, "注册成功")
	})

	// 登录接口
	r.POST("/login", func(c *gin.Context) {
		var req User
		if err := c.ShouldBindJSON(&req); err != nil {
			Fail(c, "参数错误")
			return
		}

		var user User
		db.Where("username = ? AND password = ?", req.Username, req.Password).First(&user)
		if user.ID == 0 {
			Fail(c, "用户名或密码错误")
			return
		}

		// 生成JWT令牌
		token, _ := GenerateToken(user.ID)
		Success(c, gin.H{"token": token})
	})

	r.Run(":8080")
}

// 统一响应函数
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{"code": 200, "msg": "success", "data": data})
}

func Fail(c *gin.Context, msg string) {
	c.JSON(200, gin.H{"code": 500, "msg": msg, "data": nil})
}