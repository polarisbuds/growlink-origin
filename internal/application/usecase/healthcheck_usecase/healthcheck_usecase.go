package healthcheck_usecase

import (
	"context"
	repository_interface "growlink/internal/domain/interface/repository"
)

type HealthcheckUsecase struct {
	healthCheckRepo repository_interface.HealthcheckRepository
}

func NewHealthcheckUsecase(healthCheckRepo repository_interface.HealthcheckRepository) *HealthcheckUsecase {
	return &HealthcheckUsecase{
		healthCheckRepo: healthCheckRepo,
	}
}

func (uc *HealthcheckUsecase) Check(ctx context.Context) error {
	return uc.healthCheckRepo.Healthcheck(ctx)
}
