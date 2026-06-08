# 第6天：Redis 缓存深度解析

> **前置要求**：已掌握 Go 基础、GORM 数据库操作、Gin Web 框架
> **学习目标**：理解缓存的价值，掌握 Cache-Aside 模式，能实现带优雅降级的缓存层
> **预计时间**：5-7 小时

---

## 目录

1. [为什么需要缓存？](#1-为什么需要缓存)
2. [Redis 快速回顾](#2-redis-快速回顾)
3. [Cache-Aside 模式（最常用）](#3-cache-aside-模式)
4. [缓存序列化：JSON vs MessagePack](#4-缓存序列化)
5. [优雅降级：Redis 挂了怎么办？](#5-优雅降级)
6. [DDD 中的缓存抽象](#6-ddd-中的缓存抽象)
7. [缓存更新策略对比](#7-缓存更新策略对比)
8. [动手练习](#8-动手练习)

---

## 1. 为什么需要缓存？

### 1.1 速度差距

```
操作                       耗时              比喻
────────────────────────────────────────────────────
CPU 执行一条指令            ~1 ns            你眨一下眼的 10亿分之一
读取 L1 缓存               ~1 ns            伸手拿桌上的杯子
读取内存                   ~100 ns          走到厨房倒水
Redis（网络+内存）          ~0.1-1 ms        下楼拿快递
MySQL 简单查询              ~1-10 ms         走到小区门口
MySQL 复杂查询（没索引）     ~100-1000 ms     坐地铁去市中心
```

**关键认知**：Redis 比 MySQL 快 10-100 倍，但不是免费的（增加系统复杂度、内存成本、数据一致性挑战）。

### 1.2 缓存适合什么数据？

| 适合缓存 | 不适合缓存 |
|---------|-----------|
| 读多写少（商品详情、用户信息） | 写多读少（计数器、日志） |
| 计算成本高（复杂 SQL、聚合） | 实时性要求极高（股票价格） |
| 热点数据（首页内容、热门商品） | 数据量太大（视频文件、图片原始数据） |
| 可以容忍短暂不一致 | 必须强一致性（银行余额） |

### 1.3 缓存的代价

```
收益：读速度提升 10-100 倍
代价：
  ├── 增加系统复杂度（多了一个组件要管理）
  ├── 数据一致性问题（缓存和数据库可能不同步）
  ├── 内存成本（Redis 数据全在内存中）
  └── 缓存失效时的雪崩风险（第7天讲）
```

---

## 2. Redis 快速回顾

### 2.1 连接与 Ping

```go
package main

import (
    "context"
    "fmt"
    "github.com/redis/go-redis/v9"
)

func main() {
    ctx := context.Background()

    // 创建客户端
    rdb := redis.NewClient(&redis.Options{
        Addr:     "localhost:6379",
        Password: "", // 生产环境必须设密码
        DB:       0,  // 默认用 0 号数据库
    })

    // 测试连接
    pong, err := rdb.Ping(ctx).Result()
    if err != nil {
        panic("Redis 连接失败: " + err.Error())
    }
    fmt.Println("Redis 连接成功:", pong) // 输出: PONG
}
```

### 2.2 基本操作速查

```go
ctx := context.Background()

// ── 字符串（String）── 最常用
rdb.Set(ctx, "key", "value", time.Hour)   // 设置，1小时后过期
rdb.Get(ctx, "key").Result()               // 获取 → (value, err)
rdb.Del(ctx, "key")                        // 删除
rdb.Exists(ctx, "key").Result()            // 是否存在 → (1/0, err)
rdb.Expire(ctx, "key", 30*time.Minute)     // 设置过期时间

// ── 哈希（Hash）── 存对象用
rdb.HSet(ctx, "user:1", "name", "张三")    // 设置字段
rdb.HGet(ctx, "user:1", "name").Result()   // 获取字段
rdb.HGetAll(ctx, "user:1").Result()        // 获取所有字段 → map[string]string

// ── 列表（List）── 队列/时间线
rdb.LPush(ctx, "queue", "task1")           // 左边推入
rdb.RPop(ctx, "queue").Result()            // 右边弹出 → (value, err)

// ── 集合（Set）── 去重/标签
rdb.SAdd(ctx, "tags:post:1", "Go", "Redis") // 添加成员
rdb.SMembers(ctx, "tags:post:1").Result()   // 获取所有成员

// ── 有序集合（Sorted Set）── 排行榜
rdb.ZAdd(ctx, "rank", redis.Z{Score: 100, Member: "张三"})
rdb.ZRevRange(ctx, "rank", 0, 9).Result()   // Top 10
```

---

## 3. Cache-Aside 模式（最常用）

### 3.1 什么是 Cache-Aside？

也叫"旁路缓存"——应用程序自己管理缓存和数据库的读写顺序。

```
读操作（Cache-Aside）：
┌──────────┐     ┌──────────┐     ┌──────────┐
│  App     │────▶│  Cache   │────▶│   DB     │
│          │     │ (Redis)  │     │ (MySQL)  │
└──────────┘     └──────────┘     └──────────┘
     │                │                │
     │  1. 查缓存      │                │
     │  ────────────▶ │                │
     │                │  缓存miss       │
     │  2. 查数据库    │                │
     │  ────────────────────────────▶  │
     │                │                │
     │  3. 回写缓存    │                │
     │  ────────────▶ │                │
     │                │                │
     │  4. 返回数据    │                │
     │  ◀──────────── │                │
```

### 3.2 基本实现

```go
// 无缓存的版本（每次查数据库）
func GetGoodDetail(db *gorm.DB, id uint) (*Good, error) {
    var good Good
    err := db.First(&good, id).Error
    return &good, err
}

// ✅ Cache-Aside 版本
func GetGoodDetailWithCache(rdb *redis.Client, db *gorm.DB, id uint) (*Good, error) {
    ctx := context.Background()
    cacheKey := fmt.Sprintf("good:%d", id)

    // ── 第1步：查缓存 ──
    cached, err := rdb.Get(ctx, cacheKey).Result()
    if err == nil {
        // 缓存命中！直接返回
        var good Good
        json.Unmarshal([]byte(cached), &good)
        return &good, nil
    }

    // err != nil 有两种情况：
    // - redis.Nil：key 不存在（正常的缓存 miss）
    // - 其他错误：Redis 连接问题（需要降级处理，见第5节）
    if err != redis.Nil {
        // Redis 出问题了，不是正常的 miss，记录日志
        log.Printf("Redis 异常: %v", err)
        // 降级：直接查数据库（不阻塞业务）
    }

    // ── 第2步：缓存 miss → 查数据库 ──
    var good Good
    if err := db.First(&good, id).Error; err != nil {
        return nil, err
    }

    // ── 第3步：回写缓存 ──
    data, _ := json.Marshal(good)
    // 设置过期时间：热门数据 1 小时，冷数据 10 分钟
    rdb.Set(ctx, cacheKey, data, time.Hour)

    return &good, nil
}
```

### 3.3 Cache-Aside 的写操作

```
写操作（Cache-Aside）：
  1. 更新数据库
  2. 删除缓存（不是更新缓存！）

为什么是"删除"而不是"更新"？
  - 更新缓存可能白做（马上又有新写操作覆盖）
  - 并发写可能导致缓存是旧值（时序问题）
  - 删除后，下次读操作会自然重建缓存
```

```go
// ✅ 正确的写操作：先更新 DB，再删除缓存
func UpdateGood(rdb *redis.Client, db *gorm.DB, good *Good) error {
    ctx := context.Background()
    cacheKey := fmt.Sprintf("good:%d", good.ID)

    // 1. 更新数据库
    if err := db.Save(good).Error; err != nil {
        return err // 更新失败，不删缓存
    }

    // 2. 删除缓存（失败不影响业务，下次读会重建）
    rdb.Del(ctx, cacheKey)

    return nil
}
```

### 3.4 为什么是"删缓存"而不是"更新缓存"？

```
场景：两个并发写操作

时序           线程A（改标题为X）     线程B（改标题为Y）    缓存
───────────────────────────────────────────────────────────
T1            更新DB：title=X                                X
T2                                   更新DB：title=Y         X（缓存是旧的）
T3                                   更新缓存：title=Y       Y
T4            更新缓存：title=X                              X ← 错了！

最终结果：数据库 title=Y，缓存 title=X → 数据不一致！

如果改成"删除缓存"：
T1            更新DB：title=X                                -
T2                                   更新DB：title=Y         -
T3                                   删除缓存                -
T4            删除缓存                                     -
T5            下次读 → 缓存miss → 查DB → 标题是Y ✓
```

---

## 4. 缓存序列化

### 4.1 三种方案对比

| 方案 | 速度 | 可读性 | 空间 | 适用场景 |
|------|------|--------|------|---------|
| **JSON** | 中 | ✓ 人类可读 | 大 | 通用，调试方便 |
| **MessagePack** | 快 | ✗ 二进制 | 小 | 高性能场景 |
| **Protobuf** | 最快 | ✗ 需要 .proto | 最小 | gRPC 项目，强类型 |

### 4.2 JSON 序列化（推荐入门）

```go
import "encoding/json"

// 写入缓存（序列化）
func CacheSet(rdb *redis.Client, key string, value interface{}, ttl time.Duration) error {
    data, err := json.Marshal(value)
    if err != nil {
        return fmt.Errorf("序列化失败: %w", err)
    }
    return rdb.Set(context.Background(), key, data, ttl).Err()
}

// 读取缓存（反序列化）
func CacheGet[T any](rdb *redis.Client, key string) (*T, error) {
    val, err := rdb.Get(context.Background(), key).Result()
    if err != nil {
        return nil, err
    }
    var result T
    if err := json.Unmarshal([]byte(val), &result); err != nil {
        return nil, fmt.Errorf("反序列化失败: %w", err)
    }
    return &result, nil
}

// 使用泛型版本
good, err := CacheGet[Good](rdb, "good:123")
user, err := CacheGet[User](rdb, "user:456")
```

> **注意**：JSON 序列化有性能开销。对于简单值（数字、短字符串），直接用 `strconv` 更快。对于复杂结构体，JSON 是性价比最高的选择。

### 4.3 MessagePack 序列化（高性能）

```go
import "github.com/vmihailenco/msgpack/v5"

// 序列化
data, err := msgpack.Marshal(&good)

// 反序列化
var good Good
err := msgpack.Unmarshal(data, &good)
```

**性能对比**（基准测试参考值）：

```
操作            JSON        MessagePack
─────────────────────────────────────
序列化速度      1x          2-3x 更快
数据大小        1x          0.7x（节省30%空间）
反序列化速度    1x          1.5-2x 更快
```

---

## 5. 优雅降级：Redis 挂了怎么办？

### 5.1 问题

如果 Redis 服务挂了，你的应用应该**继续运行**（只是慢一点），而不是**直接崩溃**。

```go
// ❌ 差：Redis 挂了应用也挂了
func NewRedisClient() *redis.Client {
    rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
    if _, err := rdb.Ping(ctx).Result(); err != nil {
        panic("Redis 连接失败: " + err.Error()) // ← 整个应用崩溃！
    }
    return rdb
}
```

### 5.2 方案：接口 + 双实现（策略模式）

这是 `campus-market-ddd` 项目采用的方式：

```go
// ========== 领域层：定义缓存接口 ==========
// internal/domain/repository/good_repo.go

type GoodCache interface {
    Get(ctx context.Context, id uint) (*entity.Good, error)
    Set(ctx context.Context, good *entity.Good) error
    Delete(ctx context.Context, id uint) error
}
```

```go
// ========== 基础设施层：两个实现 ==========
// internal/infrastructure/cache/redis_good_cache.go

// 实现1：Redis 缓存（正常情况）
type redisGoodCache struct {
    rdb *redis.Client
}

func (c *redisGoodCache) Get(ctx context.Context, id uint) (*entity.Good, error) {
    key := fmt.Sprintf("good:%d", id)
    val, err := c.rdb.Get(ctx, key).Result()
    if err != nil {
        return nil, err // ← redis.Nil 表示缓存 miss
    }
    var good entity.Good
    if err := json.Unmarshal([]byte(val), &good); err != nil {
        return nil, err
    }
    return &good, nil
}

func (c *redisGoodCache) Set(ctx context.Context, good *entity.Good) error {
    key := fmt.Sprintf("good:%d", good.ID)
    data, _ := json.Marshal(good)
    return c.rdb.Set(ctx, key, data, time.Hour).Err()
}

func (c *redisGoodCache) Delete(ctx context.Context, id uint) error {
    return c.rdb.Del(ctx, fmt.Sprintf("good:%d", id)).Err()
}

// 实现2：空操作缓存（Redis 挂了用这个）
type noopGoodCache struct{}

func (c *noopGoodCache) Get(ctx context.Context, id uint) (*entity.Good, error) {
    return nil, fmt.Errorf("cache unavailable") // ← 永远返回 miss
}
func (c *noopGoodCache) Set(ctx context.Context, good *entity.Good) error {
    return nil // ← 静默成功
}
func (c *noopGoodCache) Delete(ctx context.Context, id uint) error {
    return nil // ← 静默成功
}
```

```go
// ========== 工厂函数：自动选择实现 ==========
func NewRedisGoodCache(cfg *config.Config) repository.GoodCache {
    rdb := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
        Password: cfg.Redis.Password,
        DB:       cfg.Redis.DB,
    })

    // ★ 关键：连接失败 → 返回空操作缓存，不崩溃
    if _, err := rdb.Ping(context.Background()).Result(); err != nil {
        logger.Warn("Redis 不可用，缓存功能已禁用，应用将继续运行", zap.Error(err))
        return &noopGoodCache{} // ← 降级！
    }

    logger.Info("Redis 连接成功，缓存功能已启用")
    return &redisGoodCache{rdb: rdb}
}
```

### 5.3 应用层：不关心缓存是否可用

```go
// 应用层代码完全不知道底层用的是 Redis 还是 noop
func (uc *GoodUsecase) GetDetail(ctx context.Context, id uint) (*entity.Good, error) {
    // 1. 先查缓存（可能是 Redis 也可能是 noop）
    if good, err := uc.goodCache.Get(ctx, id); err == nil {
        return good, nil // 命中就返回
    }

    // 2. 缓存 miss → 查数据库（noop 永远 miss，等价于不走缓存）
    good, err := uc.goodRepo.FindByID(ctx, id)
    if err != nil {
        return nil, err
    }

    // 3. 回写缓存（noop 是空操作，不会报错）
    _ = uc.goodCache.Set(ctx, good)

    return good, nil
}
```

### 5.4 编译期接口验证

```go
// Go 的技巧：编译期验证某个类型是否实现了接口
// 放在包级别，不占用运行时开销

var _ repository.GoodCache = (*redisGoodCache)(nil) // redisGoodCache 实现了 GoodCache
var _ repository.GoodCache = (*noopGoodCache)(nil)  // noopGoodCache 也实现了 GoodCache
```

**原理**：把 `nil` 指针赋给接口变量，如果类型没有实现接口的所有方法，**编译就会报错**。这是 Go 中保证接口实现的惯用法。

---

## 6. DDD 中的缓存抽象

### 6.1 缓存应该放在哪一层？

```
位置          评价
────────────────────────────────────────
api 层        ❌ 太上层，缓存和 HTTP 无关
application   ✅ 最佳位置，编排缓存+数据库的读写顺序
domain        ❌ 领域层不应关心缓存（这属于基础设施）
infrastructure ✅ 实现缓存的代码放这里
```

### 6.2 完整的 DDD 缓存架构

```
┌───────────────────────────────────────────────┐
│  application/good_usecase.go                  │
│  ─────────────────────────────                │
│  GetDetail(id) {                              │
│      1. goodCache.Get(id)    ← 查缓存        │
│      2. goodRepo.FindByID(id) ← 查数据库     │
│      3. goodCache.Set(good)  ← 回写缓存      │
│  }                                            │
│  依赖：→ domain/repository.GoodCache（接口）  │
│        → domain/repository.GoodRepository     │
└──────────────┬────────────────────────────────┘
               │ 依赖接口
┌──────────────▼────────────────────────────────┐
│  domain/repository/good_repo.go               │
│  ─────────────────────────────                │
│  type GoodCache interface {                   │
│      Get(ctx, id) (*Good, error)              │
│      Set(ctx, *Good) error                    │
│      Delete(ctx, id) error                    │
│  }                                            │
│  依赖：→ domain/entity.Good（纯领域对象）     │
└──────────────┬────────────────────────────────┘
               │ 实现接口
┌──────────────▼────────────────────────────────┐
│  infrastructure/cache/redis_good_cache.go     │
│  ────────────────────────────────             │
│  redisGoodCache  → 正常模式（查Redis）        │
│  noopGoodCache   → 降级模式（永远miss）       │
│  依赖：→ github.com/redis/go-redis/v9         │
└───────────────────────────────────────────────┘
```

---

## 7. 缓存更新策略对比

| 策略 | 读 | 写 | 一致性 | 复杂度 | 适用场景 |
|------|----|----|--------|--------|---------|
| **Cache-Aside** | 先查缓存，miss 查 DB | 更新 DB，删缓存 | 最终一致 | 低 | **最通用，90%场景** |
| **Read-Through** | 缓存自动查 DB | 更新 DB，更新缓存 | 强一致 | 中 | 读密集型 |
| **Write-Through** | 同 Cache-Aside | 同时更新缓存和 DB | 强一致 | 中 | 写后必须立即读到新值 |
| **Write-Behind** | 同 Cache-Aside | 只写缓存，异步写 DB | 弱一致 | 高 | 写密集型（计数器、日志） |

### 7.1 各策略的代码示意

```go
// Cache-Aside（你已经在用的）
func (uc *GoodUsecase) GetDetail(ctx context.Context, id uint) (*entity.Good, error) {
    if good, err := uc.cache.Get(ctx, id); err == nil {
        return good, nil
    }
    good, _ := uc.repo.FindByID(ctx, id)
    _ = uc.cache.Set(ctx, good)
    return good, nil
}

// Read-Through（缓存层自动加载）
func (c *readThroughCache) Get(ctx context.Context, id uint) (*entity.Good, error) {
    // 缓存层自己查数据库（应用代码不知道 DB 存在）
    val, err := c.rdb.Get(ctx, key).Result()
    if err == redis.Nil {
        good, _ := c.repo.FindByID(ctx, id)
        data, _ := json.Marshal(good)
        c.rdb.Set(ctx, key, data, ttl)
        return good, nil
    }
    // ...
}

// Write-Through（同时写缓存和DB）
func (uc *GoodUsecase) Update(ctx context.Context, good *entity.Good) error {
    // 1. 更新数据库
    uc.repo.Update(ctx, good)
    // 2. 立即更新缓存（不是删除！）
    uc.cache.Set(ctx, good)
}

// Write-Behind（异步写DB）
func (uc *GoodUsecase) IncrementView(ctx context.Context, id uint) error {
    // 1. 只写缓存（立即返回）
    uc.cache.Incr(ctx, fmt.Sprintf("good:%d:views", id))
    // 2. 异步写 DB（可能延迟几秒或批量写入）
    go uc.repo.BatchUpdateViews(ctx, id) // 实际项目中用消息队列
}
```

---

## 8. 动手练习

### 练习1：为商品列表加缓存（必做）

在现有的 Gin 项目中：
1. 实现 `GET /api/goods` 接口的缓存版本
2. 关键设计问题：
   - 列表缓存用什么 key？（提示：考虑分页参数）
   - 什么时候让缓存失效？
   - TTL 设多长？（热门商品 vs 冷门商品）

```go
// 提示：列表缓存的 key 设计
key := fmt.Sprintf("goods:list:page=%d:size=%d", page, pageSize)
```

### 练习2：实现带降级的缓存工厂（必做）

参考 campus-market-ddd 的 `redis_good_cache.go`：
1. 定义 `Cache` 接口（Get, Set, Delete, Exists）
2. 实现 `redisCache`（正常版本）
3. 实现 `noopCache`（降级版本）
4. 写一个 `NewCache(cfg)` 工厂函数，自动选择实现
5. 测试：Redis 未启动时，应用是否仍能正常查数据库？

### 练习3：缓存预热（进阶）

实现一个 `WarmUpCache` 函数，在应用启动时把热点数据加载到 Redis：

```go
func WarmUpCache(repo GoodRepository, cache GoodCache) error {
    // 1. 查询最热门的 100 个商品（按浏览量排序）
    hotGoods, _ := repo.FindHotGoods(context.Background(), 100)

    // 2. 逐个写入缓存
    for _, good := range hotGoods {
        _ = cache.Set(context.Background(), &good)
    }

    log.Printf("缓存预热完成：%d 个商品", len(hotGoods))
    return nil
}
```

### 练习4：缓存命中率统计（进阶）

给缓存加一个统计 wrapper，记录命中率：

```go
type metricsCache struct {
    inner repository.GoodCache
    hits  atomic.Int64 // 原子计数器，并发安全
    miss  atomic.Int64
}

func (c *metricsCache) Get(ctx context.Context, id uint) (*entity.Good, error) {
    good, err := c.inner.Get(ctx, id)
    if err != nil {
        c.miss.Add(1)
        return nil, err
    }
    c.hits.Add(1)
    return good, nil
}

func (c *metricsCache) HitRate() float64 {
    hits := c.hits.Load()
    miss := c.miss.Load()
    if hits+miss == 0 {
        return 0
    }
    return float64(hits) / float64(hits+miss)
}
```

---

## 总结

```
缓存决策树：

你的数据是"读多写少"吗？
  ├── 不是 → 不需要缓存
  └── 是 → 继续
      │
      使用什么模式？
        ├── 90% 情况 → Cache-Aside（更新DB，删缓存）
        ├── 要求强一致性 → Write-Through
        └── 写操作极多 → Write-Behind

      缓存 Key 怎么设计？
        ├── 命名空间:业务:id → "good:123"
        ├── 带版本号 → "good:v1:123"
        └── 列表带分页 → "goods:list:p1:s20"

      Redis 挂了怎么办？
        └── 优雅降级：noop 实现，不阻塞业务

      缓存过期时间？
        ├── 热门数据 → 1-6 小时
        ├── 普通数据 → 10-30 分钟
        └── 配置数据 → 1 天
```

> **下一站**：[第7天：缓存进阶实战 —— 穿透、击穿、雪崩与分布式锁](./第7天-缓存进阶实战.md)
