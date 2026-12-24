package redis_usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
)

type TableTokenUsecase struct {
	redisRepo    repository_interface.RedisRepository
	ensure       func(...valueobject.TableTokenKey) error
	combinedHash func(...valueobject.TableTokenKey) (string, error)
}

func NewTableTokenUsecase(redisRepo repository_interface.RedisRepository) *TableTokenUsecase {
	return &TableTokenUsecase{redisRepo: redisRepo}
}

func (uc *TableTokenUsecase) SetEnsure(ensure func(...valueobject.TableTokenKey) error) {
	if uc == nil {
		return
	}
	uc.ensure = ensure
}

func (uc *TableTokenUsecase) Ensure(keys ...valueobject.TableTokenKey) error {
	if uc == nil || uc.ensure == nil {
		return nil
	}
	return uc.ensure(keys...)
}

func (uc *TableTokenUsecase) SetCombinedHash(combinedHash func(...valueobject.TableTokenKey) (string, error)) {
	if uc == nil {
		return
	}
	uc.combinedHash = combinedHash
}

func (uc *TableTokenUsecase) GetHash(ctx context.Context, tokenKey valueobject.TableTokenKey) (string, error) {
	exists, err := uc.redisRepo.IsExists(ctx, tokenKey.String())
	if err != nil {
		return "", fmt.Errorf("TableCacheの確認に失敗しました: %w", err)
	}
	if !exists {
		return "", nil
	}
	raw, err := uc.redisRepo.Get(ctx, tokenKey.String())
	if err != nil {
		return "", fmt.Errorf("TableCacheの取得に失敗しました: %w", err)
	}
	var cached struct {
		Hash string `json:"hash"`
	}
	if err = json.Unmarshal(raw, &cached); err != nil {
		return "", fmt.Errorf("TableCacheの復元に失敗しました: %w", err)
	}
	return cached.Hash, nil
}

func (uc *TableTokenUsecase) CombinedHash(ctx context.Context, keys ...valueobject.TableTokenKey) (string, error) {
	if uc.combinedHash != nil {
		return uc.combinedHash(keys...)
	}
	parts := make([]string, len(keys))
	for idx, key := range keys {
		hash, err := uc.GetHash(ctx, key)
		if err != nil {
			return "", err
		}
		if hash == "" {
			return "", nil
		}
		parts[idx] = hash
	}
	return strings.Join(parts, ":"), nil
}

func (uc *TableTokenUsecase) CheckHash(ctx context.Context, clientHash string, keys ...valueobject.TableTokenKey) (bool, string, error) {
	current, err := uc.CombinedHash(ctx, keys...)
	if err != nil {
		return false, "", err
	}
	if current == "" || clientHash == "" {
		return false, current, nil
	}
	return current == clientHash, current, nil
}
