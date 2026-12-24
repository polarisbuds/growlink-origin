package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	redis_entity "growlink/internal/domain/entity/redis"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const tableCacheTTL = 30 * time.Minute

type Store struct {
	ctx   context.Context
	redis repository_interface.RedisRepository
}

func NewStore(ctx context.Context, redisRepo repository_interface.RedisRepository) *Store {
	return &Store{ctx: ctx, redis: redisRepo}
}

func Load[T any](s *Store, key valueobject.TableTokenKey) (redis_entity.TableCache[T], bool) {
	var empty redis_entity.TableCache[T]
	if s == nil || s.redis == nil {
		return empty, false
	}
	exists, err := s.redis.IsExists(s.ctx, key.String())
	if err != nil || !exists {
		return empty, false
	}
	raw, err := s.redis.Get(s.ctx, key.String())
	if err != nil {
		return empty, false
	}
	var cached redis_entity.TableCache[T]
	if err = json.Unmarshal(raw, &cached); err != nil {
		slog.Warn("TableCacheの復元に失敗しました", "key", key.String(), "err", err)
		return empty, false
	}
	if cached.Hash == "" {
		return empty, false
	}
	return cached, true
}

func Save[T any](s *Store, key valueobject.TableTokenKey, data []T) (string, error) {
	if s == nil || s.redis == nil {
		return "", fmt.Errorf("TableCache storeが初期化されていません")
	}
	if data == nil {
		data = []T{}
	}
	cached := redis_entity.TableCache[T]{
		Data:          data,
		LastUpdatedAt: time.Now(),
		Hash:          uuid.NewString(),
	}
	if err := s.redis.Set(s.ctx, key.String(), cached, &redis.SetArgs{TTL: tableCacheTTL}); err != nil {
		return "", fmt.Errorf("TableCacheの保存に失敗しました: %w", err)
	}
	return cached.Hash, nil
}

func (s *Store) Hash(key valueobject.TableTokenKey) string {
	if s == nil || s.redis == nil {
		return ""
	}
	raw, err := s.redis.Get(s.ctx, key.String())
	if err != nil {
		return ""
	}
	var cached struct {
		Hash string `json:"hash"`
	}
	if err = json.Unmarshal(raw, &cached); err != nil {
		return ""
	}
	return cached.Hash
}

func (s *Store) Delete(keys ...valueobject.TableTokenKey) {
	if s == nil || s.redis == nil || len(keys) == 0 {
		return
	}
	names := make([]string, len(keys))
	for idx, key := range keys {
		names[idx] = key.String()
	}
	if err := s.redis.Delete(s.ctx, names...); err != nil {
		slog.Warn("TableCacheの削除に失敗しました", "err", err)
	}
}
