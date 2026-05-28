//go:build ignore

package main

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 1. 定义模型（对应数据库的 users 表）
// Gorm 会自动把结构体名转成小写复数作为表名
type User struct {
	gorm.Model // 自动添加 ID、CreatedAt、UpdatedAt、DeletedAt 四个字段
	Name       string `gorm:"type:varchar(20);not null"` // 姓名，字符串类型，长度20，不能为空
	Age        int    `gorm:"default:18"`                 // 年龄，默认值18
}

var db *gorm.DB
var rdb *redis.Client
var ctx = context.Background()

// 初始化数据库连接
func initDB() {
	dsn := "root:root123@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("MySQL 连接失败：" + err.Error())
	}
	fmt.Println("MySQL 连接成功")

	// 自动创建表（如果表不存在）
	err = db.AutoMigrate(&User{})
	if err != nil {
		panic("建表失败：" + err.Error())
	}
	fmt.Println("users 表创建成功")
}

// 初始化 Redis 连接
func initRedis() {
	rdb = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		panic("Redis 连接失败：" + err.Error())
	}
	fmt.Println("Redis 连接成功")
}

// 新增用户
func createUser(name string, age int) *User {
	user := User{Name: name, Age: age}
	db.Create(&user)
	fmt.Printf("新增用户成功：ID=%d, Name=%s, Age=%d\n", user.ID, user.Name, user.Age)
	return &user
}

// 根据ID查询用户
func getUserByID(id uint) *User {
	var user User
	db.First(&user, id) // 等价于 SELECT * FROM users WHERE id = id LIMIT 1
	if user.ID == 0 {
		fmt.Println("用户不存在")
		return nil
	}
	fmt.Printf("查询到用户：ID=%d, Name=%s, Age=%d\n", user.ID, user.Name, user.Age)
	return &user
}

// 更新用户年龄
func updateUserAge(id uint, newAge int) {
	result := db.Model(&User{}).Where("id = ?", id).Update("age", newAge)
	if result.RowsAffected == 0 {
		fmt.Println("没有用户被更新")
		return
	}
	fmt.Printf("用户ID=%d 年龄更新为 %d\n", id, newAge)
}

// 删除用户
func deleteUser(id uint) {
	result := db.Delete(&User{}, id)
	if result.RowsAffected == 0 {
		fmt.Println("没有用户被删除")
		return
	}
	fmt.Printf("用户ID=%d 删除成功\n", id)
}

func main() {
	initDB()
	initRedis()

	fmt.Println("\n--- 开始测试 CRUD 操作 ---")

	// 1. 新增3个用户
	user1 := createUser("张三", 20)
	user2 := createUser("李四", 22)
	createUser("王五", 21)

	// 2. 查询用户
	getUserByID(user1.ID)

	// 3. 更新用户年龄
	updateUserAge(user2.ID, 23)

	// 4. 删除用户
	deleteUser(user1.ID)

	fmt.Println("\n--- CRUD 操作测试完成 ---")
}
