package redis_usecase

import (
	"context"
	"encoding/json"
	"fmt"
	redis_entity "growlink/internal/domain/entity/redis"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"

	"github.com/redis/go-redis/v9"
)

const (
	op    = "RedisUsecase"
	layer = logutils.LayerUsecase
)

type UserSessionUsecase struct {
	redisRepo repository_interface.RedisRepository
}

func NewUserSessionUsecase(sessionRepo repository_interface.RedisRepository) *UserSessionUsecase {
	return &UserSessionUsecase{
		redisRepo: sessionRepo,
	}
}

func (su *UserSessionUsecase) PageTransition(ctx context.Context, uuid, pageName string, questionUUID *string) error {
	if exists, err := su.redisRepo.IsExists(ctx, uuid); err != nil || !exists {
		return fmt.Errorf("not found uuid")
	}

	valueBytes, err := su.redisRepo.Get(ctx, uuid)
	if err != nil {
		return fmt.Errorf("セッションの検索中にエラーが発生しました: %w", err)
	}
	if valueBytes == nil {
		return fmt.Errorf("not found session")
	}

	var session redis_entity.UserSession
	if err = json.Unmarshal(valueBytes, &session); err != nil {
		return fmt.Errorf("セッション値のアンマーシャルに失敗しました: %w", err)
	}

	if err := su.redisRepo.Set(ctx, uuid, session, &redis.SetArgs{KeepTTL: true}); err != nil {
		logutils.Error(ctx, layer, op+".PageTransition", "セッションの更新に失敗しました", "uuid", uuid, "jti", session.JTI, "currentPage", pageName, "err", err.Error())
		return err
	}
	return nil
}

func (su *UserSessionUsecase) IsLivingSession(ctx context.Context, uuid, jti string) bool {
	if session, err := su.GetSession(ctx, uuid); err == nil {
		return session.JTI == jti
	}
	return false
}

func (su *UserSessionUsecase) GetSession(ctx context.Context, uuid string) (*redis_entity.UserSession, error) {
	if exists, err := su.redisRepo.IsExists(ctx, uuid); err != nil || !exists {
		return nil, nil
	}

	valueBytes, err := su.redisRepo.Get(ctx, uuid)
	if err != nil && valueBytes == nil {
		logutils.Error(ctx, layer, op+".GetSessionID", "セッションの取得に失敗しました", "uuid", uuid, "err", err.Error())
		return nil, err
	}

	var session redis_entity.UserSession
	if err = json.Unmarshal(valueBytes, &session); err != nil {
		return nil, fmt.Errorf("セッション値のアンマーシャルに失敗しました: %w", err)
	}
	return &session, nil
}

func (su *UserSessionUsecase) Logout(ctx context.Context, uuid string) error {
	if exists, err := su.redisRepo.IsExists(ctx, uuid); err != nil || !exists {
		return nil
	}

	if err := su.redisRepo.Delete(ctx, uuid); err != nil {
		logutils.Error(ctx, layer, op+".Logout", "セッションの削除に失敗しました", "uuid", uuid, "err", err.Error())
		return err
	}
	return nil
}
