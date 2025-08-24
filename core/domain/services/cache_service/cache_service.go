package cacheservice

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
)

type CacheService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, val any) error
}

func NewCacheService(smartregProperties *config.SmartregProperties) (CacheService, error) {
	if smartregProperties.Cache.EnableCache {
		client := redis.NewClient(
			&redis.Options{
				Addr: fmt.Sprintf("%s:%d", smartregProperties.Cache.Host, smartregProperties.Cache.Port),
			},
		)
		return &RedisCacheService{
			client: client,
		}, nil
	}
	return nil, fmt.Errorf("cache is disabled in properties")
}
