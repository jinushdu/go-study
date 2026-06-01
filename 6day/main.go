//GO连接Redis服务器
package main

import (
	"github.com/redis/go-redis/v9"
	"fmt"
	"context"
)

var ctx  = context.Background()

func main(){
	rdb := redis.NewClient(&redis.Options{
		Addr:        "localhost:6379",
		Password:      "",
		DB: 0,

	})

	pong,err := rdb.Ping(ctx).Result() 
	if err  !=nil{
		panic("Redis连接失败," + err.Error())
	}
	fmt.Println("Redis连接成功：",pong)
}