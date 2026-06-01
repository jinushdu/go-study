// Redis缓存用户信息
/*先查 Redis，有数据直接返回；没有数据查 MySQL，
查到后写入 Redis 再返回。*/
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
    "gorm.io/driver/mysql"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var ctx = context.Background()

type User struct{
    gorm.Model
	Username string
	Password string
}

//从Redis获取用户
func getUserFromRedis(rdb *redis.Client, userID uint) (*User, error) {
	key := fmt.Sprintf("user:%d",userID)
	val, err := rdb.Get(ctx,key).Result()
	if err != nil{
		return nil,err
	}

	var user User
	if err := json.Unmarshal([]byte(val), &user); err != nil {
		return nil, err
	}
	return &user, nil
}

// 把用户写入Redis
func setUserToRedis(rdb *redis.Client, user *User) {
	key := fmt.Sprintf("user:%d", user.ID)
	userJson, _ := json.Marshal(user)
	// 设置过期时间1小时，避免缓存永久存在
	rdb.Set(ctx, key, userJson, time.Hour)
}

// 从MySQL获取用户
func getUserFromMySQL(db *gorm.DB, userID uint) (*User, error) {
	var user User
	if err := db.First(&user, userID).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// 计数器相关
// 缓存命中次数+1
func incrCacheHit(rdb *redis.Client) {
	rdb.Incr(ctx, "cache:hit")
}

// 缓存未命中次数+1
func incrCacheMiss(rdb *redis.Client) {
	rdb.Incr(ctx, "cache:miss")
}

// 获取缓存统计
func getCacheStats(rdb *redis.Client) (hit int64, miss int64) {
	hit, _ = rdb.Get(ctx, "cache:hit").Int64()
	miss, _ = rdb.Get(ctx, "cache:miss").Int64()
	return
}

// 统一的获取用户接口（缓存+数据库）
func GetUser(rdb *redis.Client, db *gorm.DB, userID uint) (*User, error) {
	// 1. 先查Redis
	user, err := getUserFromRedis(rdb, userID)
	if err == nil {
		incrCacheHit(rdb) // 缓存命中
		fmt.Println("从Redis获取用户")
		return user, nil
	}

	// 2. Redis没有，查MySQL
	incrCacheMiss(rdb) // 缓存未命中
	fmt.Println("从MySQL获取用户")
	user, err = getUserFromMySQL(db, userID)
	if err != nil {
		return nil, err
	}

	// 3. 写入Redis
	setUserToRedis(rdb, user)

	return user, nil
}

func main() {
	// 连接Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,


	
	})

	// 连接MySQL（和你之前的一样）
	dsn := "root:root123@tcp(127.0.0.1:3306)/testdb?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("MySQL连接失败: " + err.Error())
	}

	// 自动建表（如果表不存在）
	db.AutoMigrate(&User{})

	// 插入一条测试用户（如果不存在）
	var count int64
	db.Model(&User{}).Where("id = ?", 1).Count(&count)
	if count == 0 {
		db.Create(&User{
			Model:    gorm.Model{ID: 1},
			Username: "测试用户",
			Password: "123456",
		})
		fmt.Println("已插入测试用户 ID=1")
	}

	// 测试获取用户（ID=1，你之前注册的用户）
	user, err := GetUser(rdb, db, 1)
	if err != nil {
		fmt.Println("获取用户失败：", err)
		return
	}
	fmt.Println("用户信息：", user.Username)

	// 再获取一次，这次会从Redis取
	user, err = GetUser(rdb, db, 1)
	if err != nil {
		fmt.Println("获取用户失败：", err)
		return
	}
	fmt.Println("用户信息：", user.Username)

	// 显示缓存统计
	hit, miss := getCacheStats(rdb)
	total := hit + miss
	fmt.Println("\n===== 缓存统计 =====")
	fmt.Printf("总请求次数：%d\n", total)
	fmt.Printf("Redis命中：%d 次\n", hit)
	fmt.Printf("MySQL查询：%d 次\n", miss)
	if total > 0 {
		fmt.Printf("缓存命中率：%.1f%%\n", float64(hit)/float64(total)*100)
	}
}



// 页面访问量+1
func addPageView(rdb *redis.Client, pageID int) {
	key := fmt.Sprintf("page_view:%d", pageID)
	rdb.Incr(ctx, key)
}

// 获取页面访问量
func getPageView(rdb *redis.Client, pageID int) int64 {
	key := fmt.Sprintf("page_view:%d", pageID)
	count, _ := rdb.Get(ctx, key).Int64()
	return count
}