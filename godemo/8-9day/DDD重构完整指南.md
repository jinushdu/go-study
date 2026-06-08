# 🏗 校园二手交易平台 — 从传统三层到 DDD 四层架构重构指南

> 解决面试核心问题：**"你是如何搭建 Go 项目的？"**

---

## 目录

1. [面试答案：如何搭建 Go 项目](#1-面试答案如何搭建-go-项目)
2. [当前架构诊断：传统三层的 7 个致命问题](#2-当前架构诊断)
3. [DDD 四层架构设计](#3-ddd-四层架构设计)
4. [重构步骤（8 步渐进式）](#4-重构步骤)
5. [完整代码实现](#5-完整代码实现)
6. [面试延伸：能聊 30 分钟的技术深度](#6-面试延伸)

---

## 1. 面试答案：如何搭建 Go 项目

### 🎯 标准回答模板（2 分钟版本）

> "我采用 **DDD 四层架构** 来搭建 Go 项目，遵循 **标准 Go 项目布局（Standard Go Project Layout）**。
>
> 项目分为四个核心层：
> - **接口层（api）**：只做 HTTP 参数绑定和响应，不包含任何业务逻辑
> - **应用层（application）**：编排业务流程，做权限校验、事务协调，但不包含核心领域规则
> - **领域层（domain）**：放核心业务规则、实体模型、仓储接口——这层是纯 Go 代码，**零外部依赖**，可以单独单元测试
> - **基础设施层（infrastructure）**：实现仓储接口，对接 MySQL、Redis、消息队列等
>
> 依赖方向是 **外层依赖内层**：api → application → domain ← infrastructure
>
> 关键设计决策：
> 1. **依赖注入** 用 Google Wire 自动生成，编译期检查依赖完整性
> 2. **仓储模式** 让领域层定义接口、基础设施层实现，方便替换（测试用内存、生产用 MySQL）
> 3. **领域模型充血**：核心业务规则封装在实体方法里，而不是散落在 Service 里
> 4. **API 版本化**：`/api/v1/` 路由，方便后续升级
>
> 以我的校园二手交易平台为例，我把原本揉在一起的 controller/service/model 拆分成了这四层，重构后领域层可以独立测试，切换数据库只需改 infrastructure 实现。"

### 🔥 面试官追问："为什么不继续用三层架构？"

**你的回答：**
> "三层架构在项目初期没问题，但业务复杂后有三个痛点：
> 1. Service 层越来越胖，既有业务规则又有数据库操作，单测必须连 MySQL
> 2. 随便哪个包都能 import `config.DB`，依赖方向完全失控
> 3. 要换技术栈（比如 MySQL → PostgreSQL 或加一层缓存）时，改动是散弹式的
>
> DDD 四层把 '定义接口' 和 '实现接口' 分离，领域层不依赖任何框架，基础设施层可以随意替换。"

---

## 2. 当前架构诊断

### 当前项目结构（问题标注）

```
campus-market/                    # 传统三层架构
├── main.go                       # ❌ main 做了太多事（加载配置+初始化+路由）
├── config/
│   ├── config.go                 # ❌ 全局变量 AppConfig，所有包都能改
│   └── db.go                     # ❌ 全局变量 DB、RDB——万恶之源
├── model/                        # ❌ 贫血模型：只有 GORM 字段，零业务行为
│   ├── user.go
│   ├── good.go
│   └── order.go
├── controller/                   # ⚠️ 掺杂业务逻辑（CancelOrder 里直接开事务）
│   ├── user_controller.go
│   ├── good_controller.go
│   ├── order_controller.go
│   └── upload_controller.go
├── service/                      # ❌ 直接依赖 config.DB，无法单元测试
│   ├── user_service.go
│   ├── good_service.go
│   └── order_service.go
├── middleware/
├── utils/                        # ❌ 杂物堆：JWT+密码+响应+XSS 混在一起
├── pkg/
│   └── logger/
├── config.yaml
└── main_test.go                  # ❌ 集成测试必须启动真实 MySQL+Redis
```

### 7 个致命问题详解

| # | 问题 | 具体表现 | 面试怎么讲 |
|---|------|---------|-----------|
| 1 | **全局变量依赖** | `config.DB`、`config.RDB`、`config.AppConfig` 到处引用 | "违反依赖倒置原则，高层模块（service）直接依赖低层模块（数据库连接），无法替换" |
| 2 | **贫血模型** | `model.User` 只是个 struct，没有任何行为方法 | "领域逻辑散落在 service 层，违反 DDD 的充血模型原则" |
| 3 | **Service 层臃肿** | `order_service.go` 既有业务规则又有事务管理又有缓存操作 | "单一职责原则被破坏，一个文件要改的原因太多" |
| 4 | **Controller 越权** | `CancelOrder` 直接在 controller 里操作 `config.DB.Begin()` 和 `tx.Commit()` | "层间边界模糊，Controller 本该只做参数绑定，结果做了事务管理" |
| 5 | **不可测试** | service 层直接依赖 `config.DB`，单元测试必须启动 MySQL | "没有接口抽象，测试成本极高，CI 里跑不了快速单测" |
| 6 | **依赖方向混乱** | service → config, controller → service, controller → config | "没有明确的依赖方向，演变成'大泥球'" |
| 7 | **无 API 版本化** | 路由直接 `/api/goods`，v2 改接口就得 break 客户端 | "没有版本化意识，接口变更会导致所有客户端不可用" |

---

## 3. DDD 四层架构设计

### 3.1 分层架构图

```
┌──────────────────────────────────────────────────────────┐
│                    HTTP Request                          │
└────────────────────────┬─────────────────────────────────┘
                         │
┌────────────────────────▼─────────────────────────────────┐
│  api/v1/         接口层（Interface Layer）               │
│  ─────────────────────────────────────────               │
│  职责：参数绑定 校验 响应格式化                           │
│  依赖：→ application 层                                  │
│  不该做：❌ 业务判断  ❌ 事务管理  ❌ 直接查库            │
└────────────────────────┬─────────────────────────────────┘
                         │
┌────────────────────────▼─────────────────────────────────┐
│  internal/application/   应用层（Application Layer）      │
│  ─────────────────────────────────────────────           │
│  职责：流程编排 权限校验 事务管理 调用领域服务            │
│  依赖：→ domain 层                                       │
│  不该做：❌ 核心业务规则  ❌ SQL 拼装                     │
└────────────────────────┬─────────────────────────────────┘
                         │
┌────────────────────────▼─────────────────────────────────┐
│  internal/domain/     领域层（Domain Layer）★ 核心       │
│  ─────────────────────────────────────────               │
│  职责：实体（充血模型） 值对象 仓储接口 领域服务           │
│  依赖：❌ 不依赖任何层（纯 Go 代码，零外部包依赖）        │
│  测试：✅ 纯单元测试，无需数据库/Redis                   │
└────────────────────────▲─────────────────────────────────┘
                         │
┌────────────────────────┴─────────────────────────────────┐
│  internal/infrastructure/  基础设施层                     │
│  ────────────────────────────────────────                 │
│  职责：实现 domain 定义的仓储接口                         │
│  内容：persistence/(MySQL)  cache/(Redis)                 │
│  依赖：→ domain 层（实现 domain/repository 接口）         │
└──────────────────────────────────────────────────────────┘
```

### 3.2 依赖方向（核心原则）

```
┌──────────┐     ┌───────────────┐     ┌──────────┐
│   api    │────▶│  application  │────▶│  domain  │◀────│ infrastructure │
└──────────┘     └───────────────┘     └──────────┘     └────────────────┘
     │                                                       │
     │            所有层都依赖 domain                         │
     └───────────────────────────────────────────────────────┘
```

**关键约束：domain 层不 import 任何项目内的其他包（除了标准库和第三方纯工具库）**

### 3.3 目标目录结构

```
campus-market/
├── api/                          # 接口层：HTTP handler + DTO
│   └── v1/                       # API 版本化
│       ├── user_handler.go       # 用户接口
│       ├── good_handler.go       # 商品接口
│       ├── order_handler.go      # 订单接口
│       └── upload_handler.go     # 上传接口
│
├── cmd/                          # 程序入口
│   └── server/
│       ├── main.go               # 启动流程（极简）
│       └── wire.go               # Wire 依赖注入定义
│
├── internal/                     # 私有代码（外部项目无法 import）
│   │
│   ├── application/              # 应用层：用例编排
│   │   ├── user_usecase.go       # 注册 登录 获取信息
│   │   ├── good_usecase.go       # 发布 浏览 搜索 更新 删除
│   │   └── order_usecase.go      # 下单 确认 取消 查询
│   │
│   ├── domain/                   # 领域层：核心业务 ★
│   │   ├── entity/               # 充血实体
│   │   │   ├── user.go
│   │   │   ├── good.go
│   │   │   └── order.go
│   │   ├── repository/           # 仓储接口（定义，不实现）
│   │   │   ├── user_repo.go
│   │   │   ├── good_repo.go
│   │   │   └── order_repo.go
│   │   ├── service/              # 领域服务（跨实体的业务规则）
│   │   │   └── order_service.go
│   │   └── errors.go             # 领域错误定义
│   │
│   └── infrastructure/           # 基础设施层：实现仓储
│       ├── persistence/          # MySQL 实现
│       │   ├── mysql_user_repo.go
│       │   ├── mysql_good_repo.go
│       │   └── mysql_order_repo.go
│       └── cache/                # Redis 实现
│           └── redis_good_cache.go
│
├── pkg/                          # 公共工具（可被外部 import）
│   ├── config/                   # 配置加载
│   │   └── config.go
│   ├── logger/                   # 日志
│   │   └── logger.go
│   ├── jwt/                      # JWT 工具
│   │   └── jwt.go
│   ├── password/                 # 密码工具
│   │   └── password.go
│   ├── response/                 # 统一响应
│   │   └── response.go
│   └── middleware/               # HTTP 中间件
│       ├── auth.go
│       ├── cors.go
│       ├── ratelimit.go
│       └── recovery.go
│
├── configs/                      # 配置文件
│   └── config.yaml
├── docs/                         # Swagger 文档
├── deployments/                  # Docker/K8s 部署
│   ├── Dockerfile
│   └── docker-compose.yaml
├── go.mod
├── Makefile
└── .env.example
```

---

## 4. 重构步骤（8 步渐进式）

> **核心策略：小步重构，每步保证编译通过、测试不红。不要一次性全改！**

### Step 1：创建新目录结构（不删旧代码）

```
操作：新建 api/, cmd/, internal/ 三个顶层目录
验证：go build 仍成功（旧代码不变，新目录只是空壳）
耗时：5 分钟
```

### Step 2：抽取 domain 层（充血实体 + 仓储接口）

这是**最难也最重要**的一步。

#### 2.1 充血实体：把业务规则放进 model

```go
// ✅ 重构后：充血实体
// internal/domain/entity/user.go
package entity

type User struct {
    ID       uint
    Username string
    Password string   // 存的是 bcrypt 密文
    Nickname string
    Phone    string
}

// 领域行为：密码只在这里设置/校验
func (u *User) SetPassword(raw string) error {
    hashed, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
    if err != nil {
        return ErrPasswordEncrypt
    }
    u.Password = string(hashed)
    return nil
}

func (u *User) CheckPassword(raw string) bool {
    return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(raw)) == nil
}
```

```go
// ✅ 重构后：充血实体
// internal/domain/entity/good.go
package entity

type GoodStatus int

const (
    GoodStatusOnSale   GoodStatus = 1  // 在售
    GoodStatusSold     GoodStatus = 2  // 已售出
    GoodStatusOffShelf GoodStatus = 3  // 已下架
)

type Good struct {
    ID          uint
    SellerID    uint
    Title       string
    Description string
    Price       float64
    Status      GoodStatus
}

// 领域行为：判断是否可购买
func (g *Good) CanBePurchased() bool {
    return g.Status == GoodStatusOnSale
}

func (g *Good) MarkAsSold() error {
    if g.Status != GoodStatusOnSale {
        return ErrGoodNotOnSale
    }
    g.Status = GoodStatusSold
    return nil
}

func (g *Good) RestoreToOnSale() error {
    if g.Status != GoodStatusSold {
        return ErrGoodNotSold
    }
    g.Status = GoodStatusOnSale
    return nil
}

func (g *Good) IsOwnedBy(userID uint) bool {
    return g.SellerID == userID
}
```

#### 2.2 仓储接口（只定义，不实现）

```go
// internal/domain/repository/good_repo.go
package repository

type GoodRepository interface {
    Create(good *entity.Good) error
    FindByID(id uint) (*entity.Good, error)
    Update(good *entity.Good) error
    DeleteByID(id uint) error
    FindOnSale(page, pageSize int) ([]entity.Good, int64, error)
    SearchByKeyword(keyword string, page, pageSize int) ([]entity.Good, int64, error)
}
```

**验证：`go build ./internal/domain/...` 应该成功，且不依赖任何数据库包。**

### Step 3：实现 infrastructure 层（仓储实现）

把原来 service 层里的 GORM 代码搬过来，实现 Step 2 定义的接口。

```go
// internal/infrastructure/persistence/mysql_good_repo.go
package persistence

type mysqlGoodRepo struct {
    db *gorm.DB
}

func NewMySQLGoodRepo(db *gorm.DB) repository.GoodRepository {
    return &mysqlGoodRepo{db: db}
}

// 实现 repository.GoodRepository 接口的所有方法...
func (r *mysqlGoodRepo) FindByID(id uint) (*entity.Good, error) {
    var g model.GoodModel  // 数据库模型（与领域实体分离）
    if err := r.db.First(&g, id).Error; err != nil {
        return nil, err
    }
    return g.ToEntity(), nil  // 转为领域实体
}
```

**关键设计：数据库模型（PO）与领域实体（Entity）分离**

```go
// internal/infrastructure/persistence/models.go  （数据库持久化对象）
type GoodModel struct {
    gorm.Model
    UserID      uint    `gorm:"not null"`
    Title       string  `gorm:"not null"`
    Description string
    Price       float64 `gorm:"not null"`
    Status      int     `gorm:"default:1"`
}

// 转换方法
func (m *GoodModel) ToEntity() *entity.Good { ... }
func (m *GoodModel) FromEntity(g *entity.Good) { ... }
```

### Step 4：实现 application 层（用例编排）

```go
// internal/application/good_usecase.go
package application

type GoodUsecase struct {
    goodRepo   repository.GoodRepository
    goodCache  cache.GoodCache        // Redis 缓存接口（也在 domain 定义）
    orderRepo  repository.OrderRepository
}

// 构造函数——依赖注入的入口
func NewGoodUsecase(
    goodRepo repository.GoodRepository,
    goodCache cache.GoodCache,
    orderRepo repository.OrderRepository,
) *GoodUsecase {
    return &GoodUsecase{goodRepo, goodCache, orderRepo}
}

// PublishGood 发布商品（用例）
func (uc *GoodUsecase) PublishGood(ctx context.Context, sellerID uint, title, desc string, price float64) (*entity.Good, error) {
    // 1. 创建领域实体
    good := &entity.Good{
        SellerID:    sellerID,
        Title:       title,
        Description: desc,
        Price:       price,
        Status:      entity.GoodStatusOnSale,
    }

    // 2. 调用仓储
    if err := uc.goodRepo.Create(ctx, good); err != nil {
        return nil, err
    }

    return good, nil
}

// GetGoodDetail 获取商品详情（Cache-Aside 模式）
func (uc *GoodUsecase) GetGoodDetail(ctx context.Context, id uint) (*entity.Good, error) {
    // 1. 先查缓存
    if good, err := uc.goodCache.Get(ctx, id); err == nil {
        return good, nil
    }
    // 2. 缓存 miss，查数据库
    good, err := uc.goodRepo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }
    // 3. 回写缓存
    _ = uc.goodCache.Set(ctx, good)
    return good, nil
}
```

### Step 5：实现 api 层（handler）

```go
// api/v1/good_handler.go
package v1

type GoodHandler struct {
    goodUC *application.GoodUsecase
}

func NewGoodHandler(goodUC *application.GoodUsecase) *GoodHandler {
    return &GoodHandler{goodUC: goodUC}
}

func (h *GoodHandler) Publish(c *gin.Context) {
    var req PublishGoodReq
    if err := c.ShouldBindJSON(&req); err != nil {
        response.Fail(c, "参数错误")
        return
    }

    userID := c.GetUint("user_id")
    good, err := h.goodUC.PublishGood(c.Request.Context(), userID, req.Title, req.Description, req.Price)
    if err != nil {
        response.Fail(c, err.Error())
        return
    }

    response.Success(c, good)
}
```

### Step 6：依赖注入（Wire）

```go
// cmd/server/wire.go
//go:build wireinject

func InitializeApp(configPath string) (*gin.Engine, error) {
    wire.Build(
        // 配置
        config.NewConfig,
        // 数据库
        persistence.NewMySQLDB,
        persistence.NewRedisClient,
        // 仓储实现 → 满足 domain/repository 接口
        persistence.NewMySQLUserRepo,
        persistence.NewMySQLGoodRepo,
        persistence.NewMySQLOrderRepo,
        // 缓存实现
        cache.NewRedisGoodCache,
        // 应用层
        application.NewUserUsecase,
        application.NewGoodUsecase,
        application.NewOrderUsecase,
        // 接口层
        v1.NewUserHandler,
        v1.NewGoodHandler,
        v1.NewOrderHandler,
        // 路由注册
        NewRouter,
    )
    return nil, nil
}
```

### Step 7：重写 main.go（极简入口）

```go
// cmd/server/main.go
func main() {
    app, err := InitializeApp("configs/config.yaml")
    if err != nil {
        log.Fatalf("初始化失败: %v", err)
    }
    app.Run(":8080")
}
```

### Step 8：迁移中间件 + 工具包到 pkg/

```
旧位置                    →  新位置
middleware/auth.go        →  pkg/middleware/auth.go
middleware/cors.go        →  pkg/middleware/cors.go
middleware/ratelimit.go   →  pkg/middleware/ratelimit.go
middleware/recovery.go    →  pkg/middleware/recovery.go
utils/jwt.go              →  pkg/jwt/jwt.go
utils/password.go         →  pkg/password/password.go
utils/response.go         →  pkg/response/response.go
config/config.go          →  pkg/config/config.go
pkg/logger/               →  pkg/logger/（保持）
```

---

## 5. 重构前后对比（面试重点展示）

| 维度 | 重构前（传统三层） | 重构后（DDD 四层） |
|------|-------------------|-------------------|
| **依赖方向** | service → config.DB（全局变量，方向失控） | api → app → domain ← infra（单向依赖） |
| **领域模型** | 贫血：只有GORM字段，没有行为 | 充血：业务规则封装在实体方法里 |
| **可测试性** | 必须连 MySQL 才能测 service | domain 层纯单测，mock 接口即可测 app 层 |
| **数据库替换** | 需要改所有 service 文件 | 只改 infrastructure 层实现 |
| **API 版本** | 无版本，路由直接 `/api/goods` | 版本化目录 `api/v1/`、`api/v2/` |
| **依赖注入** | 没有，到处 `config.DB.Create()` | Wire 编译期生成，依赖关系可追踪 |
| **实体 vs 数据库模型** | 混合在一起（GORM tag 直接打在 model 上） | 分离：entity/ 是纯领域对象，persistence/models 是 GORM 映射 |
| **新加功能** | 在 controller/service/model 各改一点，容易漏 | 沿着依赖链从上往下加：handler → usecase → repo 接口 → repo 实现 |

---

## 6. 面试延伸：能聊 30 分钟的技术深度

### 各层回答话术

**面试官："你的接口层做了什么？"**
> "接口层只做三件事：绑定参数、调用应用层、返回响应。不做任何业务判断——参数校验用 Gin 的 binding tag，复杂校验放在领域层的工厂方法里。还做了 API 版本化，`api/v1/` 目录级隔离，v2 可以完全独立演进。"

**面试官："为什么用充血模型？"**
> "传统贫血模型里，Good struct 只是数据容器，所有逻辑散落在 service 里。比如'判断商品能否购买'这个规则，可能被 3 个 service 文件重复实现。充血模型把 `CanBePurchased()` 方法放在 Good 实体上，规则只有一处，改了不会漏。"

**面试官："仓储模式增加了复杂度，值得吗？"**
> "短期看确实多了一层接口，但三个场景下回报远超成本：
> 1. 单元测试：mock 仓储接口就能测应用层逻辑，不用连 MySQL
> 2. 缓存层切换：从 go-redis 换成 Redis Cluster 只需换一个实现
> 3. 数据库迁移：从 MySQL 换 PostgreSQL 只改 infrastructure / persistence"

**面试官："事务怎么管理？"**
> "事务放在应用层。用 `context.Context` 传递事务对象：

### 延伸讨论清单（加分项）

- [ ] **事件驱动**：订单完成后发布 `OrderConfirmed` 领域事件，用 Channel 或 RabbitMQ 异步通知
- [ ] **CQRS**：读写分离，查询走 Redis 缓存直读，命令走领域模型
- [ ] **规约模式**：复杂查询条件封装为 Specification 对象
- [ ] **聚合根**：Order 作为聚合根，统一管理 Order + Good 的一致性边界
- [ ] **单元测试覆盖率**：domain 层 100%（纯逻辑），application 层 80%（mock repo），api 层集成测试
- [ ] **限界上下文**：用户、商品、订单三个上下文，未来可独立拆微服务

---

## 附录 A：重构前后 import 依赖对比

```
重构前 service 层的依赖：              重构后 application 层的依赖：
┌──────────────────────┐               ┌──────────────────────┐
│ service/good_service │               │ application/good_uc  │
├──────────────────────┤               ├──────────────────────┤
│ campus-market/config │ ← 全局变量    │ domain/entity        │ ← 纯领域对象
│ campus-market/model  │ ← 贫血模型    │ domain/repository    │ ← 接口
│ fmt                  │               │ context              │ ← 标准库
│ encoding/json        │               └──────────────────────┘
│ time                 │
└──────────────────────┘               ✅ 只依赖接口 + 标准库
❌ 4个内部包依赖
```

---

## 附录 B：完整重构后的文件清单（24 个核心文件）

```
api/v1/user_handler.go           # 用户 HTTP 接口
api/v1/good_handler.go           # 商品 HTTP 接口
api/v1/order_handler.go          # 订单 HTTP 接口
api/v1/upload_handler.go         # 上传 HTTP 接口
api/v1/dto.go                    # 请求/响应 DTO

cmd/server/main.go               # 入口（8行极简）
cmd/server/wire.go               # Wire 依赖注入定义
cmd/server/wire_gen.go           # Wire 自动生成

internal/domain/entity/user.go   # 用户充血实体
internal/domain/entity/good.go   # 商品充血实体
internal/domain/entity/order.go  # 订单充血实体
internal/domain/repository/user_repo.go    # 用户仓储接口
internal/domain/repository/good_repo.go    # 商品仓储接口
internal/domain/repository/order_repo.go   # 订单仓储接口
internal/domain/service/order_domain.go    # 订单领域服务
internal/domain/errors.go        # 领域错误

internal/application/user_usecase.go   # 用户用例
internal/application/good_usecase.go   # 商品用例
internal/application/order_usecase.go  # 订单用例

internal/infrastructure/persistence/mysql_user_repo.go
internal/infrastructure/persistence/mysql_good_repo.go
internal/infrastructure/persistence/mysql_order_repo.go
internal/infrastructure/cache/redis_good_cache.go

pkg/config/config.go
pkg/logger/logger.go
pkg/jwt/jwt.go
pkg/password/password.go
pkg/response/response.go
pkg/middleware/auth.go
pkg/middleware/cors.go
pkg/middleware/ratelimit.go
pkg/middleware/recovery.go
pkg/middleware/xss.go
```

---

> **重构的最后一句话**：不是为了架构而架构，而是让每一层的职责像刀切一样清晰——接口层不写 SQL，领域层不写 HTTP，基础设施层不做业务判断。
