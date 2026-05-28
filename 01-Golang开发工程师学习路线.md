# Golang 开发工程师 — 完整学习路线

---

## 第一阶段：Go 语言基础（4-6 周）

### 1.1 环境搭建与第一个程序

```bash
# 下载安装 Go（推荐 1.21+）
# 配置 GOPATH 和 Go Modules
go version
go mod init hello
```

**学习目标**：能独立搭建 Go 开发环境，运行第一个 HTTP 服务。

### 1.2 基础语法

| 主题 | 核心内容 | 练习 |
|------|---------|------|
| 变量与类型 | `var`, `:=`, int/string/bool/float, 零值 | 写一个类型转换小程序 |
| 控制流 | `if`, `for`, `switch`, `defer` | 用 for 写九九乘法表 |
| 数组与切片 | `[5]int`, `[]int`, `make`, `append`, `copy` | 实现一个动态扩容的切片操作 |
| Map | `map[string]int`, 增删改查, 遍历 | 统计一段文本中每个单词出现次数 |
| 函数 | 多返回值, 命名返回值, 可变参数, 闭包 | 写一个 accumulate 闭包函数 |
| 指针 | `*T`, `&`, new vs make | 实现 swap 函数交换两个值 |
| 结构体 | `type X struct`, 方法, 嵌入 | 设计一个简单的 Student 管理系统 |
| 接口 | `interface`, 类型断言, 空接口 | 为不同形状实现 Area() 接口 |

### 1.3 核心必掌握的标准库

```go
// 这些是面试高频 + 实际开发常用的标准库
import (
    "fmt"          // 格式化输出
    "net/http"     // HTTP 服务端/客户端
    "encoding/json"// JSON 序列化/反序列化
    "io"           // 读写操作
    "os"           // 文件、环境变量
    "strings"      // 字符串操作
    "strconv"      // 字符串与数字互转
    "time"         // 时间处理
    "sync"         // 并发同步
    "context"      // 上下文控制
    "errors"       // 错误处理
)
```

**实战练习**：写一个命令行 TODO 工具，支持增删改查并保存到 JSON 文件。
//todo命令行工具
package main

import(
	"encoding/json"
  "fmt"
	"os"	
)

type Todo struct{
	ID int
	Task string
}

const file = "todos.json"
//主函数
func main(){
	args := os.Args

	if len(args) < 2{
		fmt.Println("go run main.go add 写作业   ->  添加任务")
		fmt.Println("go run main.go list     ->  查看所有任务")
		return
	}
    //处理命令
	switch args[1]{
	case "add":
		add(args[2])
	case "list":
		list()
	}
}
//添加
func add(task string){
	todos := readFile()

	newtodo := Todo{
		ID: len(todos)+1,
        Task:task,
	}
	todos = append(todos,newtodo)

	saveFile(todos)

	fmt.Println("添加成功:",task)
}

//遍历所有
func list(){
	todos := readFile()
	fmt.Println("\n   任务列表:")
	for _, todo := range todos{
		fmt.Printf("%d.%s\n",todo.ID,todo.Task)
	}
}

//读取文件
func readFile() []Todo{
	var todos []Todo

	if _, err := os.Stat(file);os.IsNotExist(err){
		return todos
	} 

	data, _ := os.ReadFile(file)
	json.Unmarshal(data,&todos)
	return todos
 
}

//保存文件
func saveFile(todos []Todo){
	data,_ := json.MarshalIndent(todos,"","  ")
	os.WriteFile(file,data,0644)
}
---

## 第二阶段：Go 并发编程（2-3 周）

这是 Go 语言的核心优势，也是面试必考点。

### 2.1 goroutine 与 channel

```go
// goroutine — 轻量级线程
go func() {
    fmt.Println("并发执行")
}()

// channel — goroutine 之间的通信
ch := make(chan int)
ch <- 42        // 发送
v := <-ch       // 接收

// 带缓冲的 channel
ch := make(chan int, 10)

// select 多路复用
select {
case msg := <-ch1:
    // ...
case ch2 <- data:
    // ...
default:
    // 非阻塞
}
```

### 2.2 sync 包

| 工具 | 用途 | 场景 |
|------|------|------|
| `sync.Mutex` | 互斥锁 | 保护共享变量 |
| `sync.RWMutex` | 读写锁 | 读多写少 |
| `sync.WaitGroup` | 等待一组 goroutine 完成 | 批量并发任务 |
| `sync.Once` | 确保只执行一次 | 单例初始化 |
| `sync.Pool` | 对象池 | 减少 GC 压力 |

### 2.3 context 包

```go
// 这是控制 goroutine 生命周期的核心工具
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

select {
case <-ctx.Done():
    fmt.Println("超时或取消:", ctx.Err())
case result := <-doWork(ctx):
    fmt.Println("完成:", result)
}
```

**实战练习**：写一个并发爬虫，用 goroutine 爬取多个 URL，用 channel 收集结果，context 控制超时。

---

## 第三阶段：Go Web 框架（2-3 周）

### 3.1 Gin 框架（主流选择）

```go
// 最流行的 Go Web 框架
r := gin.Default()

// 路由分组
api := r.Group("/api")
{
    api.GET("/users", listUsers)
    api.POST("/users", createUser)
    api.GET("/users/:id", getUser)
    api.PUT("/users/:id", updateUser)
    api.DELETE("/users/:id", deleteUser)
}

// 中间件
r.Use(gin.Logger())
r.Use(gin.Recovery())
r.Use(cors.Default())

r.Run(":8080")
```

### 3.2 必学中间件

- **日志**：记录请求耗时、状态码
- **跨域 CORS**：前后端分离必备
- **JWT 认证**：用户登录与鉴权
- **参数校验**：`binding:"required"` 标签
- **错误恢复**：`gin.Recovery()` 防崩溃
- **限流**：保护服务不被刷爆

### 3.3 项目结构规范

```
project/
├── cmd/           # 入口文件
├── internal/      # 私有代码
│   ├── handler/   # 控制器（处理 HTTP 请求）
│   ├── service/   # 业务逻辑
│   ├── model/     # 数据模型
│   ├── dao/       # 数据库操作
│   └── middleware/ # 中间件
├── config/        # 配置文件
├── pkg/           # 可复用的公共库
├── go.mod         # 模块定义
└── go.sum         # 依赖校验
```

**实战练习**：用 Gin 写一个 RESTful 博客 API（用户注册登录 + 文章 CRUD + 分类标签）。

---

## 第四阶段：MySQL 数据库（3-4 周）

### 4.1 SQL 基础

```sql
-- 必会操作
SELECT ... FROM ... WHERE ... ORDER BY ... LIMIT ...
INSERT INTO ... VALUES ...
UPDATE ... SET ... WHERE ...
DELETE FROM ... WHERE ...

-- JOIN（面试高频）
-- INNER JOIN：取交集
-- LEFT JOIN：保留左表全部
-- RIGHT JOIN：保留右表全部

-- 子查询
SELECT * FROM users WHERE id IN (
    SELECT user_id FROM orders WHERE amount > 100
);

-- GROUP BY + 聚合函数
SELECT category, COUNT(*), AVG(price)
FROM products GROUP BY category
HAVING COUNT(*) > 10;
```

### 4.2 索引（面试必考）

```sql
-- 索引类型
-- B+Tree 索引（最常用）
-- 哈希索引（等值查询）
-- 全文索引（文本搜索）

-- 创建索引
CREATE INDEX idx_name ON users(name);
CREATE INDEX idx_name_age ON users(name, age);  -- 联合索引

-- 最左前缀原则（重点！）
-- 联合索引 (a, b, c) 只有查询条件包含 a 才能用到索引
-- WHERE a=1 AND b=2  →  能用到
-- WHERE b=2 AND c=3  →  用不到
```

### 4.3 事务与锁

```sql
-- 事务四大特性：ACID
START TRANSACTION;
UPDATE accounts SET balance = balance - 100 WHERE id = 1;
UPDATE accounts SET balance = balance + 100 WHERE id = 2;
COMMIT;  -- 或 ROLLBACK;

-- 隔离级别（面试高频）
-- READ UNCOMMITTED  →  脏读
-- READ COMMITTED    →  不可重复读
-- REPEATABLE READ   →  幻读（MySQL 默认，通过 MVCC + Gap Lock 解决）
-- SERIALIZABLE      →  串行化，性能最差
```

### 4.4 Go 中操作 MySQL

```go
// 使用 sqlx 或 GORM
import "gorm.io/gorm"

type User struct {
    ID   uint   `gorm:"primaryKey"`
    Name string `gorm:"size:100;not null"`
    Age  int
}

db.Where("age > ?", 18).Order("created_at desc").Limit(10).Find(&users)
```

**实战练习**：为之前的博客 API 加上数据库持久化，实现分页查询、模糊搜索。

---

## 第五阶段：Redis（2-3 周）

### 5.1 五种基本数据结构

| 类型 | 命令示例 | 典型场景 |
|------|---------|---------|
| String | `SET key val`, `GET key`, `INCR key` | 缓存、计数器、分布式锁 |
| Hash | `HSET key field val`, `HGETALL key` | 存储对象、用户信息 |
| List | `LPUSH`, `RPOP`, `LRANGE` | 消息队列、最新列表 |
| Set | `SADD`, `SINTER`, `SUNION` | 标签、共同好友 |
| Sorted Set | `ZADD`, `ZRANGEBYSCORE` | 排行榜、延迟队列 |

### 5.2 缓存三大问题

```
缓存穿透：查一个不存在的数据，请求打到 DB
  → 解决：布隆过滤器、缓存空值

缓存击穿：热点 key 过期，大量请求打到 DB
  → 解决：互斥锁、永不过期 + 异步更新

缓存雪崩：大量 key 同时过期
  → 解决：过期时间加随机值、多级缓存
```

### 5.3 Go 中操作 Redis

```go
import "github.com/go-redis/redis/v8"

rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

// 缓存
rdb.Set(ctx, "user:1", userJSON, 10*time.Minute)

// 分布式锁
ok, _ := rdb.SetNX(ctx, "lock:order:1", "locked", 10*time.Second).Result()
```

---

## 第六阶段：TCP/HTTP 网络协议（2 周）

### 6.1 TCP

```
三次握手：
Client → [SYN] → Server
Server → [SYN+ACK] → Client
Client → [ACK] → Server

四次挥手：
主动方 → [FIN] → 被动方
被动方 → [ACK] → 主动方
被动方 → [FIN] → 主动方
主动方 → [ACK] → 被动方

面试必问：为什么是三次握手而不是两次？
答：防止已失效的连接请求到达服务器，避免资源浪费。
```

### 6.2 HTTP

```
常用状态码：
2xx → 200 OK, 201 Created, 204 No Content
3xx → 301 永久重定向, 302 临时重定向, 304 Not Modified
4xx → 400 Bad Request, 401 Unauthorized, 403 Forbidden, 404 Not Found
5xx → 500 Internal Server Error, 502 Bad Gateway, 503 Service Unavailable

HTTP 1.1 vs 2.0 vs 3.0：
1.1 → 支持持久连接 Keep-Alive，管道化
2.0 → 多路复用、头部压缩、服务器推送
3.0 → 基于 QUIC (UDP)，0-RTT 连接
```

---

## 第七阶段：Elasticsearch（2 周）

### 7.1 核心概念

```
传统 DB     vs     Elasticsearch
Database    ←→    Index
Table       ←→    Type（7.x 后逐步废弃，统一为 _doc）
Row         ←→    Document
Column      ←→    Field

倒排索引原理：
"Go 是一门编程语言" → 分词 → ["Go", "是", "一门", "编程", "语言"]
每个词 → 出现该词的文档 ID 列表
搜 "Go" → 直接定位到文档
```

### 7.2 基本操作

```json
// 创建索引
PUT /users
{
  "mappings": {
    "properties": {
      "name": {"type": "text"},
      "age":  {"type": "integer"},
      "bio":  {"type": "text"}
    }
  }
}

// 搜索（DSL 查询）
GET /users/_search
{
  "query": {
    "bool": {
      "must": [
        {"match": {"name": "小明"}}
      ],
      "filter": [
        {"range": {"age": {"gte": 18, "lte": 30}}}
      ]
    }
  }
}
```

### 7.3 Go 中使用 ES

```go
import "github.com/elastic/go-elasticsearch/v8"

es, _ := elasticsearch.NewDefaultClient()
res, _ := es.Search(
    es.Search.WithIndex("users"),
    es.Search.WithBody(strings.NewReader(queryJSON)),
)
```

---

## Golang 岗学习资源推荐

| 资源 | 说明 |
|------|------|
| 《Go 程序设计语言》 | Go 圣经，Kernighan 著 |
| Go 官方文档 + Tour of Go | 入门首选 |
| 《Go 语言高性能编程》 | 进阶优化 |
| 《MySQL 必知必会》 | SQL 快速入门 |
| 《Redis 设计与实现》 | 深入理解 Redis |
| 《计算机网络：自顶向下》 | 网络协议基础 |
| Gin 官方文档 | Web 框架实践 |
| Go 面试题（GitHub 搜 go-interview） | 面试刷题 |

---

## Golang 岗项目实战建议

准备 2-3 个能拿出手的项目：

1. **RESTful API 服务**（必做）：用户系统 + 文章管理 + JWT 认证 + MySQL + Redis 缓存
2. **IM 即时通讯**（加分项）：WebSocket + goroutine 并发 + Redis 存储在线状态
3. **日志分析系统**（加分项）：用 Gin 收集日志 → 写入 Elasticsearch → 提供搜索接口
