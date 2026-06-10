package services

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"ai-cloud/models"
)

var redisState = struct {
	sync.Mutex
	client *redis.Client
	dsn    string
}{}

func RedisClient(db *gorm.DB) *redis.Client {
	if getServiceConfigValue(db, "redis_status", "0") != "1" {
		return nil
	}
	host := getServiceConfigValue(db, "redis_host", "127.0.0.1")
	port := getServiceConfigValue(db, "redis_port", "6379")
	password := getServiceConfigValue(db, "redis_password", "")
	dbIndex := getServiceConfigInt(db, "redis_db", 0)
	dsn := fmt.Sprintf("%s:%s:%s:%d", host, port, password, dbIndex)

	redisState.Lock()
	defer redisState.Unlock()
	if redisState.client != nil && redisState.dsn == dsn {
		return redisState.client
	}
	if redisState.client != nil {
		_ = redisState.client.Close()
	}
	client := redis.NewClient(&redis.Options{Addr: host + ":" + port, Password: password, DB: dbIndex})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		redisState.client = nil
		redisState.dsn = ""
		return nil
	}
	redisState.client = client
	redisState.dsn = dsn
	return client
}

func getServiceConfigValue(db *gorm.DB, key, defaultValue string) string {
	var value string
	if err := db.Model(&models.SysConfig{}).Where("`key` = ?", key).Pluck("value", &value).Error; err != nil || value == "" {
		return defaultValue
	}
	return value
}

func getServiceConfigInt(db *gorm.DB, key string, defaultValue int) int {
	value := getServiceConfigValue(db, key, "")
	if value == "" {
		return defaultValue
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return n
}
