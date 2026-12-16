package healthcheck_usecase

import (
	"context"
	repository_interface "growlink/internal/domain/interface/repository"
)

type redisPinger interface {
	Ping(ctx context.Context) error
}

type HealthcheckUsecase struct {
	healthCheckRepo repository_interface.HealthcheckRepository
	redis           redisPinger
}

func NewHealthcheckUsecase(healthCheckRepo repository_interface.HealthcheckRepository, redis redisPinger) *HealthcheckUsecase {
	return &HealthcheckUsecase{
		healthCheckRepo: healthCheckRepo,
		redis:           redis,
	}
}

func (uc *HealthcheckUsecase) Check(ctx context.Context) error {
	if err := uc.healthCheckRepo.Healthcheck(ctx); err != nil {
		return err
	}
	return uc.redis.Ping(ctx)
}
