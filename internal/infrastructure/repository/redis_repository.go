package repository

import (
	"context"
	"encoding/json"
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

func (sr *RedisRepository) IsExists(ctx context.Context, uuid string) bool {
	if err := sr.redisCli.Get(ctx, uuid).Err(); err != nil {
		return false
	}
	return true
}

func (sr *RedisRepository) Get(ctx context.Context, uuid string) (value []byte, err error) {
	result := sr.redisCli.Get(ctx, uuid)
	if err := result.Err(); err != nil {
		return nil, fmt.Errorf("セッション情報の取得（共通）に失敗しました: %w", err)
	}

	resultValue, err := result.Bytes()
	if err != nil {
		return nil, fmt.Errorf("Session取得結果不正: %w", err)
	}

	return resultValue, nil
}

func (sr *RedisRepository) Set(ctx context.Context, uuid string, value any, isKeepExpiration *bool) error {
	sessionBytes, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("セッションのJSONMarshalに失敗しました: %w", err)
	}

	if isKeepExpiration != nil && *isKeepExpiration {
		if err := sr.redisCli.SetArgs(ctx, uuid, sessionBytes, redis.SetArgs{
			KeepTTL: true,
		}).Err(); err != nil {
			return fmt.Errorf("TTLKeepでのセッションのセットに失敗しました: %w", err)
		}
		return nil
	}

	if err := sr.redisCli.Set(ctx, uuid, sessionBytes, time.Hour).Err(); err != nil {
		return fmt.Errorf("セッションのセットに失敗しました: %w", err)
	}

	return nil
}

func (sr *RedisRepository) Delete(ctx context.Context, uuids ...string) error {
	num, err := sr.redisCli.Del(ctx, uuids...).Result()
	if err != nil {
		logutils.Error(ctx, logutils.LayerRepository, "RedisRepository.Delete", "データ削除失敗", slog.Any("uuids", uuids))
		return fmt.Errorf("既存データの削除に失敗しました: %w", err)
	}
	slog.Info("セッション削除処理成功", slog.Any("uuids", uuids), "削除件数", num)
	return nil
}
