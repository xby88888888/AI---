package services

import (
	"context"
	"fmt"
	"sync"
	"time"

	"gorm.io/gorm"

	"ai-cloud/models"
)

var limiterPool = struct {
	sync.Mutex
	items map[string]chan struct{}
}{items: map[string]chan struct{}{}}

func TryRunLimited(key string, limit int, fn func() error) (bool, error) {
	if limit <= 0 {
		limit = 10
	}
	limiterPool.Lock()
	sem, ok := limiterPool.items[key]
	if !ok || cap(sem) != limit {
		sem = make(chan struct{}, limit)
		limiterPool.items[key] = sem
	}
	limiterPool.Unlock()

	select {
	case sem <- struct{}{}:
		defer func() { <-sem }()
		return true, fn()
	default:
		return false, fmt.Errorf("当前模型调用繁忙，请稍后重试")
	}
}

func TryRunZZLimited(db *gorm.DB, zzID uint, fn func() error) (bool, error) {
	limit := getServiceConfigInt(db, "zz_concurrency_limit", 5)
	if limit <= 0 {
		return true, fn()
	}
	return TryRunDistributedLimited(db, fmt.Sprintf("zz:%d", zzID), limit, "当前站长并发请求过多，请稍后重试", fn)
}

func TryRunDistributedLimited(db *gorm.DB, key string, limit int, busyMsg string, fn func() error) (bool, error) {
	if limit <= 0 {
		return true, fn()
	}
	if client := RedisClient(db); client != nil {
		ctx := context.Background()
		redisKey := "ai-cloud:concurrency:" + key
		count, err := client.Incr(ctx, redisKey).Result()
		if err == nil {
			client.Expire(ctx, redisKey, 30*time.Minute)
			if count > int64(limit) {
				client.Decr(ctx, redisKey)
				return false, fmt.Errorf("%s", busyMsg)
			}
			defer client.Decr(ctx, redisKey)
			return true, fn()
		}
	}
	return TryRunLimited(key, limit, fn)
}

func CheckRateLimit(db *gorm.DB, key string, limit int, window time.Duration) (bool, error) {
	if limit <= 0 {
		return true, nil
	}
	if window <= 0 {
		window = time.Minute
	}
	if client := RedisClient(db); client != nil {
		ctx := context.Background()
		redisKey := "ai-cloud:rate:" + key
		count, err := client.Incr(ctx, redisKey).Result()
		if err != nil {
			return true, nil
		}
		if count == 1 {
			client.Expire(ctx, redisKey, window)
		}
		return count <= int64(limit), nil
	}
	return checkMemoryRateLimit(key, limit, window), nil
}

func TryRunChannelLimited(db *gorm.DB, channelID uint, limit int, fn func() error) (bool, error) {
	if channelID == 0 {
		return TryRunLimited("channel:0", limit, fn)
	}
	if limit <= 0 {
		limit = 10
	}
	if client := RedisClient(db); client != nil {
		return TryRunDistributedLimited(db, fmt.Sprintf("channel:%d", channelID), limit, "当前渠道调用繁忙，请稍后重试", fn)
	}
	res := db.Model(&models.Channel{}).Where("id = ? AND current_calls < ?", channelID, limit).Update("current_calls", gorm.Expr("current_calls + 1"))
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, fmt.Errorf("当前渠道调用繁忙，请稍后重试")
	}
	defer db.Model(&models.Channel{}).Where("id = ? AND current_calls > 0", channelID).Update("current_calls", gorm.Expr("current_calls - 1"))
	return true, fn()
}

var rateLimiterPool = struct {
	sync.Mutex
	items map[string][]time.Time
}{items: map[string][]time.Time{}}

func checkMemoryRateLimit(key string, limit int, window time.Duration) bool {
	now := time.Now()
	cutoff := now.Add(-window)
	rateLimiterPool.Lock()
	defer rateLimiterPool.Unlock()
	items := rateLimiterPool.items[key]
	kept := items[:0]
	for _, t := range items {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= limit {
		rateLimiterPool.items[key] = kept
		return false
	}
	kept = append(kept, now)
	rateLimiterPool.items[key] = kept
	return true
}
