package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	logutils "growlink/internal/shared/logUtils"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisRepository struct {
	redisCli *redis.Client
}

func NewSessionRepository(redisCli *redis.Client) *RedisRepository {
	return &RedisRepository{
		redisCli: redisCli,
	}
}

func (sr *RedisRepository) Ping(ctx context.Context) error {
	if err := sr.redisCli.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("Redisへの疎通確認に失敗しました: %w", err)
	}
	return nil
}

func (sr *RedisRepository) IsExists(ctx context.Context, key string) (bool, error) {
	if err := sr.redisCli.Get(ctx, key).Err(); err != nil {
		if errors.Is(err, redis.Nil) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (sr *RedisRepository) Get(ctx context.Context, key string) (value []byte, err error) {
	result := sr.redisCli.Get(ctx, key)
	if err := result.Err(); err != nil {
		return nil, fmt.Errorf("セッション情報の取得（共通）に失敗しました: %w", err)
	}

	resultValue, err := result.Bytes()
	if err != nil {
		return nil, fmt.Errorf("Session取得結果不正: %w", err)
	}

	return resultValue, nil
}

func (sr *RedisRepository) Set(ctx context.Context, key string, value any, args *redis.SetArgs) error {
	sessionBytes, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("セッションのJSONMarshalに失敗しました: %w", err)
	}

	if args != nil {
		if err := sr.redisCli.SetArgs(ctx, key, sessionBytes, *args).Err(); err != nil {
			return fmt.Errorf("TTLKeepでのセッションのセットに失敗しました: %w", err)
		}
		return nil
	}

	if err := sr.redisCli.Set(ctx, key, sessionBytes, time.Hour).Err(); err != nil {
		return fmt.Errorf("セッションのセットに失敗しました: %w", err)
	}

	return nil
}

func (sr *RedisRepository) Delete(ctx context.Context, keys ...string) error {
	num, err := sr.redisCli.Del(ctx, keys...).Result()
	if err != nil {
		logutils.Error(ctx, logutils.LayerRepository, "RedisRepository.Delete", "データ削除失敗", slog.Any("uuids", keys))
		return fmt.Errorf("既存データの削除に失敗しました: %w", err)
	}
	slog.Info("セッション削除処理成功", slog.Any("keys", keys), "削除件数", num)
	return nil
}
