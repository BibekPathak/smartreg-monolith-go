package cacheservice_test

import (
	"context"
	"testing"

	"github.com/smarbltech/smartreg-monolith-go/core/domain/config"
	cacheservice "github.com/smarbltech/smartreg-monolith-go/core/domain/services/cache_service"
)

func TestMain(m *testing.M) {
	m.Run()
}

func TestGetSet(t *testing.T) {
	smartregProperties, _ := config.LoadConfig()

	cacheService, err := cacheservice.NewCacheService(smartregProperties)
	if err != nil {
		t.Fatal("could not build cache service: ", err)
	}

	ctx := context.Background()
	err = cacheService.Set(ctx, "test_key", "test_val")
	if err != nil {
		t.Fatalf("could not set key: %s", err)
	}

	val, err := cacheService.Get(ctx, "test_key")
	if err != nil {
		t.Fatalf("could not get key: %s", err)
	}
	if val != "test_val" {
		t.Fatalf("expected %s, got - %s", "test_val", val)
	}

}
