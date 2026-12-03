package repository

import (
	"context"
	"database/sql"
	"fmt"

	"gorm.io/gorm"
)

type HealthcheckRepository struct {
	sqlDB *sql.DB
}

func NewHealthcheckRepository(ctx context.Context, db *gorm.DB) (*HealthcheckRepository, error) {
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("Healthcheck用のsql.DBインスタンスの作成に失敗しました: %w", err)
	}

	return &HealthcheckRepository{sqlDB: sqlDB}, nil
}

func (repo *HealthcheckRepository) Healthcheck(ctx context.Context) error {
	return repo.sqlDB.PingContext(ctx)
}
