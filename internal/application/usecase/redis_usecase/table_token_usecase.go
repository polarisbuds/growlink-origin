package redis_usecase

import (
	"context"
	"fmt"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type TableTokenUsecase struct {
	redisRepo repository_interface.RedisRepository
}

func NewTableTokenUsecase(redisRepo repository_interface.RedisRepository) *TableTokenUsecase {
	return &TableTokenUsecase{
		redisRepo: redisRepo,
	}
}

func (uc *TableTokenUsecase) SetTableToken(ctx context.Context, tokenKey valueobject.TableTokenKey) (token string, err error) {
	token = uuid.NewString()
	if err = uc.redisRepo.Set(ctx, tokenKey.String(), token, &redis.SetArgs{
		TTL:     30 * time.Minute,
		KeepTTL: false,
	}); err != nil {
		return "", fmt.Errorf("TableTokenの保存に失敗しました: %w", err)
	}
	return token, nil
}

func (uc *TableTokenUsecase) GetTableToken(ctx context.Context, tokenKey valueobject.TableTokenKey) (token string, err error) {
	byteToken, err := uc.redisRepo.Get(ctx, tokenKey.String())
	if err != nil {
		return "", fmt.Errorf("TableTokenの取得に失敗しました: %w", err)
	}
	return string(byteToken), nil
}

func (uc *TableTokenUsecase) CheckToken(ctx context.Context, tokenKey valueobject.TableTokenKey, token string) (match bool, err error) {
	currentToken, err := uc.GetTableToken(ctx, tokenKey)
	if err != nil {
		return false, fmt.Errorf("TableToken比較の取得に失敗しました: %w", err)
	}
	return currentToken == token, nil
}
