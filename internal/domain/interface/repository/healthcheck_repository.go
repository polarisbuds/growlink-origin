package repository_interface

import "context"

type HealthcheckRepository interface {
	Healthcheck(ctx context.Context) error
}
