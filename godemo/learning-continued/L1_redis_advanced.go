// 第7天配套代码：Redis 缓存进阶实战
// 包含：分布式锁、缓存空值、互斥锁防击穿、随机TTL防雪崩
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// ============================================================
// 1. Redis 分布式锁
// ============================================================

// RedisLock Redis 分布式锁
type RedisLock struct {
	rdb   *redis.Client
	key   string
	value string // UUID，标识锁的持有者
	ttl   time.Duration
}

// NewRedisLock 创建分布式锁
func NewRedisLock(rdb *redis.Client, resourceKey string, ttl time.Duration) *RedisLock {
	return &RedisLock{
		rdb:   rdb,
		key:   fmt.Sprintf("lock:%s", resourceKey),
		value: randomHex(16),
		ttl:   ttl,
	}
}

// TryLock 非阻塞获取锁
// 返回 true 表示获取成功
func (l *RedisLock) TryLock(ctx context.Context) (bool, error) {
	// SET key value NX EX ttl
	return l.rdb.SetNX(ctx, l.key, l.value, l.ttl).Result()
}

// Lock 阻塞获取锁（带超时）
func (l *RedisLock) Lock(ctx context.Context, maxWait time.Duration) (bool, error) {
	deadline := time.Now().Add(maxWait)
	for {
		ok, err := l.TryLock(ctx)
		if err != nil {
			return false, err
		}
		if ok {
			return true, nil
		}
		if time.Now().After(deadline) {
			return false, fmt.Errorf("获取锁超时: %s", l.key)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// Unlock 安全释放锁（Lua 脚本保证原子性）
func (l *RedisLock) Unlock(ctx context.Context) error {
	script := `
		if redis.call("GET", KEYS[1]) == ARGV[1] then
			return redis.call("DEL", KEYS[1])
		else
			return 0
		end
	`
	result, err := l.rdb.Eval(ctx, script, []string{l.key}, l.value).Result()
	if err != nil {
		return fmt.Errorf("释放锁失败: %w", err)
	}
	if result.(int64) == 0 {
		return fmt.Errorf("锁已过期或被其他进程持有")
	}
	return nil
}

// ============================================================
// 2. 缓存空值（防穿透）
// ============================================================

const nullMarker = "__NULL__" // 空值标记

// CacheSet 写入缓存
func CacheSet(rdb *redis.Client, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("序列化失败: %w", err)
	}
	return rdb.Set(context.Background(), key, data, ttl).Err()
}

// CacheSetNull 缓存空值（防穿透）
func CacheSetNull(rdb *redis.Client, key string) error {
	return rdb.Set(context.Background(), key, nullMarker, 5*time.Minute).Err()
}

// CacheGet 读取缓存（支持空值标记）
// 返回值说明：
//   - (value, true, nil): 缓存命中且有数据
//   - (nil, false, nil): 缓存命中但数据确实不存在（空值标记）
//   - (nil, false, error): 缓存未命中或其他错误
func CacheGet(rdb *redis.Client, key string, target interface{}) (bool, error) {
	val, err := rdb.Get(context.Background(), key).Result()
	if err == redis.Nil {
		return false, nil // 缓存 miss（正常情况）
	}
	if err != nil {
		return false, err // Redis 异常
	}

	// 空值标记：数据确定不存在
	if val == nullMarker {
		return false, nil // 等同于"未找到"
	}

	// 正常数据
	if err := json.Unmarshal([]byte(val), target); err != nil {
		return false, fmt.Errorf("反序列化失败: %w", err)
	}
	return true, nil
}

// ============================================================
// 3. 互斥锁防击穿（单机版）
// ============================================================

// MutexCache 带互斥锁的缓存
type MutexCache struct {
	rdb    *redis.Client
	locks  sync.Map // key → *sync.Mutex
	dbFind func(id uint) (interface{}, error) // 模拟数据库查询
}

// NewMutexCache 创建带互斥锁的缓存
func NewMutexCache(rdb *redis.Client, dbFind func(uint) (interface{}, error)) *MutexCache {
	return &MutexCache{rdb: rdb, dbFind: dbFind}
}

// GetOrLoad 获取或加载数据（防击穿）
func (mc *MutexCache) GetOrLoad(id uint) (interface{}, error) {
	ctx := context.Background()
	cacheKey := fmt.Sprintf("good:%d", id)

	// 1. 先查缓存
	var result map[string]interface{}
	found, err := CacheGet(mc.rdb, cacheKey, &result)
	if err != nil {
		return nil, err
	}
	if found {
		return result, nil
	}

	// 2. 获取该 key 的互斥锁
	muI, _ := mc.locks.LoadOrStore(cacheKey, &sync.Mutex{})
	mu := muI.(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()

	// 3. ★ 双重检查（其他 goroutine 可能已更新缓存）
	if found, _ := CacheGet(mc.rdb, cacheKey, &result); found {
		return result, nil
	}

	// 4. 查数据库
	data, err := mc.dbFind(id)
	if err != nil {
		// 缓存空值（防穿透）
		_ = CacheSetNull(mc.rdb, cacheKey)
		return nil, err
	}

	// 5. 回写缓存（加随机 TTL 防雪崩）
	ttl := time.Hour + time.Duration(randomInt(0, 1800))*time.Second
	_ = CacheSet(mc.rdb, cacheKey, data, ttl)

	return data, nil
}

// ============================================================
// 4. 工具函数
// ============================================================

func randomHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func randomInt(min, max int64) int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(max-min))
	if err != nil {
		return min
	}
	return min + n.Int64()
}

// ============================================================
// 5. 综合使用示例
// ============================================================

func main() {
	ctx := context.Background()

	// 连接 Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	if _, err := rdb.Ping(ctx).Result(); err != nil {
		fmt.Printf("⚠ Redis 不可用: %v（示例继续运行）\n", err)
		return
	}
	fmt.Println("✓ Redis 连接成功")

	// ── 示例1：分布式锁 ──
	fmt.Println("\n=== 分布式锁示例 ===")
	lock := NewRedisLock(rdb, "resource:order:123", 30*time.Second)

	acquired, _ := lock.TryLock(ctx)
	if acquired {
		fmt.Println("✓ 获取锁成功")
		// 模拟业务处理
		time.Sleep(100 * time.Millisecond)
		if err := lock.Unlock(ctx); err != nil {
			fmt.Printf("✗ 释放锁失败: %v\n", err)
		} else {
			fmt.Println("✓ 释放锁成功")
		}
	} else {
		fmt.Println("✗ 获取锁失败（资源被占用）")
	}

	// 并发抢锁演示
	fmt.Println("\n=== 并发抢锁演示 ===")
	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			lock2 := NewRedisLock(rdb, "resource:order:456", 10*time.Second)
			acquired, _ := lock2.TryLock(ctx)
			if acquired {
				mu.Lock()
				successCount++
				mu.Unlock()
				fmt.Printf("  goroutine-%d: 获取锁成功\n", id)
				time.Sleep(50 * time.Millisecond)
				lock2.Unlock(ctx)
			} else {
				fmt.Printf("  goroutine-%d: 获取锁失败\n", id)
			}
		}(i)
	}
	wg.Wait()
	fmt.Printf("✓ 5个goroutine中 %d 个获取到了锁\n", successCount)

	// ── 示例2：缓存空值防穿透 ──
	fmt.Println("\n=== 缓存空值防穿透 ===")
	rdb.Del(ctx, "good:99999")

	// 第一次查询（不存在）→ 缓存空值
	fmt.Println("第1次查询 good:99999（不存在）:")
	var result map[string]interface{}
	found, _ := CacheGet(rdb, "good:99999", &result)
	fmt.Printf("  found=%v\n", found)
	_ = CacheSetNull(rdb, "good:99999")
	fmt.Println("  已缓存空值标记")

	// 第二次查询（命中空值缓存）
	fmt.Println("第2次查询 good:99999（命中空值缓存）:")
	found, _ = CacheGet(rdb, "good:99999", &result)
	fmt.Printf("  found=%v（不会查数据库）\n", found)

	// ── 示例3：随机 TTL 防雪崩 ──
	fmt.Println("\n=== 随机TTL防雪崩 ===")
	for i := 1; i <= 5; i++ {
		base := time.Hour
		jitter := time.Duration(randomInt(0, 1800)) * time.Second
		ttl := base + jitter
		fmt.Printf("  key%d TTL = %v\n", i, ttl.Round(time.Second))
	}
	fmt.Println("✓ 过期时间分散在60~90分钟之间，不会同时过期")

	fmt.Println("\n=== 所有示例执行完毕 ===")
}
