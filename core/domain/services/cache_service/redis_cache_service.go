package cacheservice

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCacheService struct {
	client               *redis.Client
	longExpirationTime   int
	mediumExpirationTime int
	shortExpirationTime  int
}

// Get implements CacheService.
func (r *RedisCacheService) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

// Set implements CacheService.
func (r *RedisCacheService) Set(ctx context.Context, key string, val any) error {
	return r.client.Set(ctx, key, val, time.Duration(r.shortExpirationTime)).Err()
}
