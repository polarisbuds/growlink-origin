package repository_interface

//go:generate go tool mockgen -typed -source=$GOFILE -destination=mock/mock_$GOFILE -package=mock

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisRepository interface {
	Set(ctx context.Context, key string, value any, args *redis.SetArgs) error
	Get(ctx context.Context, key string) (value []byte, err error)
	IsExists(ctx context.Context, key string) (bool, error)
	Delete(ctx context.Context, keys ...string) error
}
