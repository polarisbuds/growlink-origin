package cache

import (
	"context"

	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
)

type CachedSystemSettingsRepository struct {
	inner repository_interface.SystemSettingsRepository
	cache *MasterCache
}

func NewCachedSystemSettingsRepository(inner repository_interface.SystemSettingsRepository, cache *MasterCache) *CachedSystemSettingsRepository {
	repo := &CachedSystemSettingsRepository{inner: inner, cache: cache}
	if cache != nil {
		cache.Register(valueobject.SystemSettingsToken, repo.refresh)
	}
	return repo
}

func (r *CachedSystemSettingsRepository) refresh() error {
	row, err := r.inner.GetSingleton()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.SystemSettingsToken, []entity.SystemSettings{*row})
	return err
}

func (r *CachedSystemSettingsRepository) GetSingleton() (*entity.SystemSettings, error) {
	rows, err := LoadOrFill(r.cache, valueobject.SystemSettingsToken, func() ([]entity.SystemSettings, error) {
		row, loadErr := r.inner.GetSingleton()
		if loadErr != nil {
			return nil, loadErr
		}
		return []entity.SystemSettings{*row}, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return r.inner.GetSingleton()
	}
	row := rows[0]
	return &row, nil
}

func (r *CachedSystemSettingsRepository) Update(settings *entity.SystemSettings) error {
	if err := r.inner.Update(settings); err != nil {
		return err
	}
	return r.cache.AfterWrite(false, nil, valueobject.SystemSettingsToken)
}

type CachedLineWorksMessageSettingRepository struct {
	inner repository_interface.LineWorksMessageSettingRepository
	cache *MasterCache
}

func NewCachedLineWorksMessageSettingRepository(inner repository_interface.LineWorksMessageSettingRepository, cache *MasterCache) *CachedLineWorksMessageSettingRepository {
	repo := &CachedLineWorksMessageSettingRepository{inner: inner, cache: cache}
	if cache != nil {
		cache.Register(valueobject.LineWorksMessageSettingsToken, repo.refresh)
	}
	return repo
}

func (r *CachedLineWorksMessageSettingRepository) refresh() error {
	rows, err := r.inner.List()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.LineWorksMessageSettingsToken, rows)
	return err
}

func (r *CachedLineWorksMessageSettingRepository) List() ([]entity.LineWorksMessageSetting, error) {
	return LoadOrFill(r.cache, valueobject.LineWorksMessageSettingsToken, r.inner.List, nil)
}
func (r *CachedLineWorksMessageSettingRepository) Create(setting *entity.LineWorksMessageSetting) error {
	if err := r.inner.Create(setting); err != nil {
		return err
	}
	return r.cache.AfterWrite(false, nil, valueobject.LineWorksMessageSettingsToken)
}
func (r *CachedLineWorksMessageSettingRepository) Update(setting *entity.LineWorksMessageSetting) error {
	if err := r.inner.Update(setting); err != nil {
		return err
	}
	return r.cache.AfterWrite(false, nil, valueobject.LineWorksMessageSettingsToken)
}
func (r *CachedLineWorksMessageSettingRepository) GetByUUID(id uuid.UUID) (*entity.LineWorksMessageSetting, error) {
	return r.inner.GetByUUID(id)
}
func (r *CachedLineWorksMessageSettingRepository) GetLineWorksMessageByKind(ctx context.Context, kind valueobject.LineWorksMessageKind) (*entity.LineWorksMessageSetting, error) {
	return r.inner.GetLineWorksMessageByKind(ctx, kind)
}
