//GORM 推荐的闭包事务（自动事务）写法

package main

import (
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	gorm.Model
	Username string `gorm:"size:50;not null;unique"`
	Password string `gorm:"size:100;not null"`
}

// 全局db，项目初始化时赋值
var db *gorm.DB

// 统一成功响应
func Success(c *gin.Context, msg string) {
	c.JSON(200, gin.H{"code": 0, "msg": msg})
}

// 统一失败响应
func Fail(c *gin.Context, msg string) {
	c.JSON(400, gin.H{"code": -1, "msg": msg})
}

func main() {
	// 初始化数据库（省略，你已有）
	dsn := "root:root123@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, _ = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	db.AutoMigrate(&User{})

	r := gin.Default()

	// 注册接口：闭包事务（GORM推荐）
	r.POST("/register", func(c *gin.Context) {
		var user User
		// 1. 绑定前端JSON参数
		if err := c.ShouldBindJSON(&user); err != nil {
			Fail(c, "参数错误："+err.Error())
			return
		}

		// 2. 闭包事务：自动Begin、自动Commit/Rollback
		err := db.Transaction(func(tx *gorm.DB) error {
			// 🔒 所有操作都用 tx，不要用 db！

			// 3. 检查用户名是否存在
			var count int64
			if err := tx.Model(&User{}).Where("username = ?", user.Username).Count(&count).Error; err != nil {
				return err // 返回错误 → 自动回滚
			}
			if count > 0 {
				return gorm.ErrDuplicatedKey // 自定义“用户名已存在”错误
			}

			// 4. 创建用户
			if err := tx.Create(&user).Error; err != nil {
				return err // 创建失败 → 自动回滚
			}

			return nil // 返回nil → 自动提交
		})

		// 5. 处理事务结果
		if err != nil {
			if err == gorm.ErrDuplicatedKey {
				Fail(c, "用户名已存在")
			} else {
				Fail(c, "注册失败："+err.Error())
			}
			return
		}

		Success(c, "注册成功")
	})

	r.Run(":8080")
}