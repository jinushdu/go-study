# 🎓 校园二手交易平台（Campus Market）

基于 **Go + Gin + GORM + Redis** 的校园二手交易 RESTful API 服务，是面试展示项目。

## 📋 目录

- [技术栈](#-技术栈)
- [项目结构](#-项目结构)
- [架构设计](#-架构设计)
- [快速开始](#-快速开始)
- [API 文档](#-api-文档)
- [业务状态机](#-业务状态机)
- [运行测试](#-运行测试)
- [面试亮点](#-面试亮点)

## 🔧 技术栈

| 技术 | 用途 |
|------|------|
| **Go 1.25** | 主语言 |
| **Gin** | HTTP 框架 + 中间件 |
| **GORM** | ORM（MySQL 驱动） |
| **Redis** | 商品详情缓存（Cache-Aside 模式） |
| **JWT** | 无状态身份认证 |
| **Swagger** | 自动生成 API 文档 |
| **UUID** | 订单号生成 |
| **bcrypt** | 密码加密 |

## 📁 项目结构

```
campus-market/
├── main.go              # 入口：配置加载 → 路由注册 → 启动服务
├── main_test.go         # 全流程集成测试（10步场景）
├── config.yaml          # 应用配置（数据库/Redis/JWT）
├── Makefile             # 常用命令
├── .env.example         # 环境变量示例
│
├── config/              # 配置模块
│   ├── config.go        # YAML 配置加载 + 环境变量覆盖
│   └── db.go            # MySQL/Redis 连接池初始化
│
├── model/               # 数据模型（GORM）
│   ├── user.go          # 用户
│   ├── good.go          # 商品（status: 1=在售 2=售出）
│   └── order.go         # 订单（status: 1=待确认 2=完成 3=取消）
│
├── controller/          # HTTP 控制器（参数校验 → 调用Service → 返回JSON）
│   ├── user_controller.go
│   ├── good_controller.go
│   └── order_controller.go
│
├── service/             # 业务逻辑层
│   ├── user_service.go
│   ├── good_service.go  # Redis Cache-Aside 缓存策略
│   └── order_service.go # 下单事务（查商品→锁状态→建订单→更新商品）
│
├── middleware/           # 中间件
│   ├── auth.go          # JWT 认证（Bearer Token）
│   └── recovery.go      # 全局 panic 捕获
│
├── utils/               # 工具函数
│   ├── jwt.go           # JWT 生成/解析
│   ├── password.go      # bcrypt 密码哈希
│   └── response.go      # 统一 JSON 响应格式
│
└── docs/                # Swagger 自动生成文档
    ├── docs.go
    ├── swagger.json
    └── swagger.yaml
```

## 🏗 架构设计

### 三层架构 + 中间件

```
Request ──→ Gin Router ──→ Logger/Recovery/Auth 中间件
                                │
                    ┌───────────┴───────────┐
                    │     Controller 层      │  ← 参数校验、权限检查
                    │   (HTTP 请求处理)       │
                    └───────────┬───────────┘
                                │
                    ┌───────────┴───────────┐
                    │      Service 层        │  ← 业务逻辑 + 事务 + 缓存
                    │    (核心业务逻辑)       │
                    └───────────┬───────────┘
                                │
                    ┌───────────┴───────────┐
                    │    Model + DB/Redis    │  ← GORM + Redis Cache-Aside
                    └───────────────────────┘
```

### 缓存策略：Cache-Aside

```
读商品:  Redis 命中? → 返回缓存
         ↓ miss
         MySQL 查询 → 写入 Redis（TTL=1h）→ 返回

写商品:  MySQL 更新/删除 → 删除 Redis 缓存
         （下次读取自动重建）
```

### 订单事务

下单操作涉及两表修改（商品状态 + 新建订单），使用 **GORM 事务**保证原子性：

```
BEGIN
  → SELECT good (行锁)
  → 校验商品状态 / 防止自买
  → INSERT order
  → UPDATE good SET status=2
COMMIT → 删除商品 Redis 缓存
```

## 🚀 快速开始

### 前置条件

- Go 1.21+
- MySQL 8.0+（需创建数据库 `campus_market`）
- Redis 6.0+

### 1. 创建数据库

```sql
CREATE DATABASE campus_market DEFAULT CHARSET utf8mb4;
```

### 2. 修改配置

编辑 `config.yaml`，修改数据库密码等。也支持环境变量覆盖：

```bash
export DB_DSN="root:你的密码@tcp(127.0.0.1:3306)/campus_market?charset=utf8mb4&parseTime=True&loc=Local"
export JWT_SECRET="你的密钥"
```

### 3. 启动服务

```bash
# 直接运行
go run main.go

# 或使用 Makefile
make run
```

服务启动后，GORM 会自动创建 `users`、`goods`、`orders` 三张表。

### 4. 访问 Swagger

浏览器打开 **http://localhost:8080/swagger/index.html**，在线调试所有 API。

## 📡 API 文档

### 用户模块

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/register` | 无 | 用户注册 |
| POST | `/api/login` | 无 | 登录获取 JWT |
| GET | `/api/user/info` | Bearer | 获取当前用户信息 |

### 商品模块

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| GET | `/api/goods` | 无 | 分页获取在售商品列表 |
| GET | `/api/goods/:id` | 无 | 获取商品详情（带缓存） |
| POST | `/api/goods` | Bearer | 发布商品 |
| PUT | `/api/goods/:id` | Bearer | 更新自己的商品 |
| DELETE | `/api/goods/:id` | Bearer | 删除自己的商品 |

### 订单模块

| 方法 | 路径 | 认证 | 说明 |
|------|------|------|------|
| POST | `/api/orders` | Bearer | 创建订单 |
| GET | `/api/orders` | Bearer | 我的订单（买方+卖方） |
| GET | `/api/orders/:id` | Bearer | 订单详情 |
| PUT | `/api/orders/:id/confirm` | Bearer | 确认收货 |
| PUT | `/api/orders/:id/cancel` | Bearer | 取消订单（恢复商品在售） |

### 统一响应格式

```json
{
  "code": 0,        // 0=成功, 1=失败
  "msg": "success",
  "data": {}
}
```

## 🔄 业务状态机

### 商品状态流转

```
┌──────┐  买家下单   ┌──────┐
│ 在售  │ ────────→ │ 售出  │
│ (1)  │ ←──────── │ (2)  │
└──────┘  取消订单   └──────┘
```

### 订单状态流转

```
┌────────┐  确认收货  ┌────────┐
│ 待确认  │ ────────→ │ 已完成  │
│  (1)   │           │  (2)   │
└────────┘           └────────┘
     │
     │ 取消
     ▼
┌────────┐
│ 已取消  │
│  (3)   │
└────────┘
```

## 🧪 运行测试

```bash
# 全流程集成测试（需要 MySQL + Redis）
make test

# 所有测试
make test-all
```

### 测试覆盖场景（10 步）

```
Step 1-2:  注册卖家A + 买家B → 登录获取 Token
Step 3:    卖家A 发布二手自行车（¥200）
Step 4:    买家B 浏览商品列表 & 详情
Step 5:    买家B 创建订单
Step 6:    验证商品→已售出，重复购买被拒绝
Step 7:    买家B 查看「我的订单」（买方视角）
Step 8:    卖家A 查看「我的订单」（卖方视角）
Step 9:    买家B 确认收货 → 订单完成
Step 10:   新建订单→取消→商品恢复「在售」
```

## 💡 面试亮点

1. **三层架构** — Controller → Service → Model 分层解耦，职责清晰
2. **Redis 缓存** — Cache-Aside 策略，缓存失效处理完善
3. **事务保证** — 下单操作使用 GORM 事务确保原子性
4. **JWT 认证** — 无状态 Token，中间件统一鉴权
5. **全局异常处理** — 自定义 Recovery 中间件捕获 panic，服务不崩溃
6. **统一响应格式** — `{code, msg, data}` 标准 JSON 响应
7. **全流程集成测试** — 覆盖注册→交易→确认→取消的完整业务流程
8. **Swagger 文档** — 自动生成 API 文档，在线调试
9. **配置管理** — YAML + 环境变量覆盖，符合 12-Factor App
10. **安全性** — bcrypt 密码哈希、JWT 过期、权限校验、防止自买

### 可以延伸讨论的方向

- 如何用 **RabbitMQ/Kafka** 做订单异步处理？
- 如何用 **Elasticsearch** 做商品全文搜索？
- 如何用 **WebSocket** 实现买卖双方实时聊天？
- 如何做 **分布式锁**（Redis SETNX）防止超卖？
- 如何设计 **微服务拆分**（用户服务 / 商品服务 / 订单服务）？
