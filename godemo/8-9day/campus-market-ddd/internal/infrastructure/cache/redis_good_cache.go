// 商品缓存的 Redis 实现（Redis 不可用时降级为空操作）
package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"campus-market-ddd/internal/domain/entity"
	"campus-market-ddd/internal/domain/repository"
	"campus-market-ddd/pkg/config"
	"campus-market-ddd/pkg/logger"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// 编译期验证
var _ repository.GoodCache = (*redisGoodCache)(nil)
var _ repository.GoodCache = (*noopGoodCache)(nil)

// redisGoodCache Redis 缓存实现
type redisGoodCache struct {
	rdb *redis.Client
}

// noopGoodCache 空操作缓存（Redis 不可用时的降级方案）
type noopGoodCache struct{}

func (c *noopGoodCache) Get(ctx context.Context, id uint) (*entity.Good, error) {
	return nil, fmt.Errorf("cache unavailable")
}
func (c *noopGoodCache) Set(ctx context.Context, good *entity.Good) error { return nil }
func (c *noopGoodCache) Delete(ctx context.Context, id uint) error       { return nil }

// NewRedisGoodCache 创建 Redis 缓存
// Redis 不可用时自动降级为空操作缓存，不阻塞应用启动
func NewRedisGoodCache(cfg *config.Config) repository.GoodCache {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		logger.Warn("Redis 不可用，缓存功能已禁用，应用将继续运行", zap.Error(err))
		return &noopGoodCache{}
	}

	logger.Info("Redis 连接成功，缓存功能已启用")
	return &redisGoodCache{rdb: rdb}
}

func (c *redisGoodCache) Get(ctx context.Context, id uint) (*entity.Good, error) {
	key := fmt.Sprintf("good:%d", id)
	val, err := c.rdb.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var good entity.Good
	if err := json.Unmarshal([]byte(val), &good); err != nil {
		return nil, err
	}
	return &good, nil
}

func (c *redisGoodCache) Set(ctx context.Context, good *entity.Good) error {
	key := fmt.Sprintf("good:%d", good.ID)
	data, err := json.Marshal(good)
	if err != nil {
		return err
	}
	return c.rdb.Set(ctx, key, data, time.Hour).Err()
}

func (c *redisGoodCache) Delete(ctx context.Context, id uint) error {
	key := fmt.Sprintf("good:%d", id)
	return c.rdb.Del(ctx, key).Err()
}
