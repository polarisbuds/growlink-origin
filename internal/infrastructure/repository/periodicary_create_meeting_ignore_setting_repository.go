package repository

import (
	"context"
	"errors"
	"fmt"
	"growlink/internal/domain/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PeriodicaryCreateMeetingIgnoreSettingRepository struct {
	ctx context.Context
	db  *gorm.DB
}

func NewPeriodicaryCreateMeetingIgnoreSettingRepository(ctx context.Context, dp *gorm.DB) *PeriodicaryCreateMeetingIgnoreSettingRepository {
	return &PeriodicaryCreateMeetingIgnoreSettingRepository{ctx: ctx, db: dp}
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) GetAll() (ret0 []entity.PeriodicaryCreateMeetingIgnoreSetting, err error) {
	rows, err := gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](repo.db).
		Order("created_at DESC, id DESC").
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("定期面談作成除外設定の全取得に失敗しました: %w", err)
	}
	return rows, nil
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) GetByUUID(id uuid.UUID) (ret0 *entity.PeriodicaryCreateMeetingIgnoreSetting, err error) {
	row, err := gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](repo.db).Where("uuid = ?", id).First(repo.ctx)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("定期面談作成除外設定の取得に失敗しました: %w", err)
	}
	return &row, nil
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) GetByUUIDs(uuids []uuid.UUID) (ret0 []entity.PeriodicaryCreateMeetingIgnoreSetting, err error) {
	if len(uuids) == 0 {
		return []entity.PeriodicaryCreateMeetingIgnoreSetting{}, nil
	}
	uuidStrs := make([]string, len(uuids))
	for idx := range uuids {
		uuidStrs[idx] = uuids[idx].String()
	}
	rows, err := gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](repo.db).
		Where("uuid IN ?", uuidStrs).
		Order("id ASC").
		Find(repo.ctx)
	if err != nil {
		return nil, fmt.Errorf("定期面談作成除外設定の取得に失敗しました: %w", err)
	}
	return rows, nil
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) Create(row *entity.PeriodicaryCreateMeetingIgnoreSetting) (err error) {
	if row == nil {
		return fmt.Errorf("作成対象の定期面談作成除外設定が空です")
	}
	if err = gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](repo.db).Create(repo.ctx, row); err != nil {
		return fmt.Errorf("定期面談作成除外設定の作成に失敗しました: %w", err)
	}
	return nil
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) Creates(rows []entity.PeriodicaryCreateMeetingIgnoreSetting) (err error) {
	if len(rows) == 0 {
		return nil
	}
	err = repo.db.WithContext(repo.ctx).Transaction(func(tx *gorm.DB) error {
		const batchSize = 500
		if err := gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](tx).CreateInBatches(repo.ctx, &rows, batchSize); err != nil {
			return fmt.Errorf("定期面談作成除外設定の一括作成に失敗しました: %w", err)
		}
		return nil
	})
	return err
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) DeleteByUUID(id uuid.UUID) (err error) {
	if _, err = gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](repo.db).
		Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).
		Where("uuid = ?", id).
		Delete(repo.ctx); err != nil {
		return fmt.Errorf("定期面談作成除外設定の削除に失敗しました: %w", err)
	}
	return nil
}

func (repo *PeriodicaryCreateMeetingIgnoreSettingRepository) DeleteByUUIDs(uuids []uuid.UUID) (err error) {
	if len(uuids) == 0 {
		return nil
	}
	uuidStrs := make([]string, len(uuids))
	for idx := range uuids {
		uuidStrs[idx] = uuids[idx].String()
	}
	if _, err = gorm.G[entity.PeriodicaryCreateMeetingIgnoreSetting](repo.db).
		Scopes(func(stmt *gorm.Statement) { stmt.Unscoped = true }).
		Where("uuid IN ?", uuidStrs).
		Delete(repo.ctx); err != nil {
		return fmt.Errorf("定期面談作成除外設定の削除に失敗しました: %w", err)
	}
	return nil
}
