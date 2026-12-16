package redis_usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	logutils "growlink/internal/shared/logUtils"
	"time"
)

const (
	op    = "RedisUsecase"
	layer = logutils.LayerUsecase
)

type UserSessionUsecase struct {
	redisRepo repository_interface.SessionRepository
}

func NewUserSessionUsecase(sessionRepo repository_interface.SessionRepository) *UserSessionUsecase {
	return &UserSessionUsecase{
		redisRepo: sessionRepo,
	}
}

func (su *UserSessionUsecase) Login(ctx context.Context, uuid, jti, pageName string, activeAt time.Time) error {
	session := entity.UserSession{
		Key: uuid,
		Value: entity.UserSessionValue{
			JTI:            jti,
			CurrentPage:    entity.CurrentPage{Name: pageName},
			LastActivateAt: &activeAt,
		},
	}

	if err := su.redisRepo.Set(ctx, uuid, session, nil); err != nil {
		logutils.Error(ctx, layer, op+".Login", "セッションの作成に失敗しました", "uuid", uuid, "jti", jti, "currentPage", pageName, "err", err.Error())
		return err
	}
	return nil
}

func (su *UserSessionUsecase) PageTransition(ctx context.Context, uuid, pageName string, questionUUID *string) error {
	if !su.redisRepo.IsExists(ctx, uuid) {
		return fmt.Errorf("not found uuid")
	}

	valueBytes, err := su.redisRepo.Get(ctx, uuid)
	if err != nil {
		return fmt.Errorf("セッションの検索中にエラーが発生しました: %w", err)
	}
	if valueBytes == nil {
		return fmt.Errorf("not found session")
	}

	var session entity.UserSession
	if err = json.Unmarshal(valueBytes, &session); err != nil {
		return fmt.Errorf("セッション値のアンマーシャルに失敗しました: %w", err)
	}
	session.Value.CurrentPage = entity.CurrentPage{
		Name:         pageName,
		QuestionUUID: questionUUID,
	}

	isKeepExpiration := true
	if err := su.redisRepo.Set(ctx, uuid, session, &isKeepExpiration); err != nil {
		logutils.Error(ctx, layer, op+".PageTransition", "セッションの更新に失敗しました", "uuid", uuid, "jti", session.Value.JTI, "currentPage", pageName, "err", err.Error())
		return err
	}
	return nil
}

func (su *UserSessionUsecase) GetSession(ctx context.Context, uuid string) (*entity.UserSession, error) {
	if !su.redisRepo.IsExists(ctx, uuid) {
		return nil, nil
	}

	valueBytes, err := su.redisRepo.Get(ctx, uuid)
	if err != nil && valueBytes == nil {
		logutils.Error(ctx, layer, op+".GetSessionID", "セッションの取得に失敗しました", "uuid", uuid, "err", err.Error())
		return nil, err
	}

	var session entity.UserSession
	if err = json.Unmarshal(valueBytes, &session); err != nil {
		return nil, fmt.Errorf("セッション値のアンマーシャルに失敗しました: %w", err)
	}
	return &session, nil
}

func (su *UserSessionUsecase) Logout(ctx context.Context, uuid string) error {
	if !su.redisRepo.IsExists(ctx, uuid) {
		return nil
	}

	if err := su.redisRepo.Delete(ctx, uuid); err != nil {
		logutils.Error(ctx, layer, op+".Logout", "セッションの削除に失敗しました", "uuid", uuid, "err", err.Error())
		return err
	}
	return nil
}