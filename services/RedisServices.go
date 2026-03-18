package services

import (
	"context"
	"time"
)

type RedisServices interface {
	Set(ctx context.Context, key string, value any, ttl time.Duration) error

	Get(ctx context.Context, key string) (any, error)

	Delete(ctx context.Context, key string) error

	Exists(ctx context.Context, key string) (bool, error)

	IsExistKeyValue(ctx context.Context, key string, value interface{}) (bool, error)
}
