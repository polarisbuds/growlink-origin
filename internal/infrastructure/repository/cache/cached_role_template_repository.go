package cache

import (
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
)

type CachedRoleRepository struct {
	inner repository_interface.RoleRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func (r *CachedRoleRepository) BindDirty(dirty *TxDirty) *CachedRoleRepository {
	r.dirty = dirty
	return r
}

func NewCachedRoleRepository(inner repository_interface.RoleRepository, cache *MasterCache, inTx bool) *CachedRoleRepository {
	repo := &CachedRoleRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.RolesToken, repo.refresh)
	}
	return repo
}

func (r *CachedRoleRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.RolesToken, rows)
	return err
}
func (r *CachedRoleRepository) GetAll() ([]entity.Role, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.RolesToken, r.inner.GetAll, nil)
}
func (r *CachedRoleRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.RolesToken)
}
func (r *CachedRoleRepository) Create(role *entity.Role) error {
	if err := r.inner.Create(role); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedRoleRepository) Update(role *entity.Role) error {
	if err := r.inner.Update(role); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedRoleRepository) Delete(id uint) error {
	if err := r.inner.Delete(id); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedRoleRepository) GetByUUID(roleUUID uuid.UUID) (*entity.Role, error) {
	return r.inner.GetByUUID(roleUUID)
}
func (r *CachedRoleRepository) GetByUUIDs(roleUUID []string) ([]entity.Role, error) {
	return r.inner.GetByUUIDs(roleUUID)
}
func (r *CachedRoleRepository) GetByName(name string) (*entity.Role, error) {
	return r.inner.GetByName(name)
}
func (r *CachedRoleRepository) CountMembersByRoleID(roleID uint) (int64, error) {
	return r.inner.CountMembersByRoleID(roleID)
}

type CachedTemplateRepository struct {
	inner repository_interface.TemplateRepository
	cache *MasterCache
}

func NewCachedTemplateRepository(inner repository_interface.TemplateRepository, cache *MasterCache) *CachedTemplateRepository {
	repo := &CachedTemplateRepository{inner: inner, cache: cache}
	if cache != nil {
		cache.Register(valueobject.TemplatesToken, repo.refresh)
	}
	return repo
}

func (r *CachedTemplateRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.TemplatesToken, StripTemplateSecrets(rows))
	return err
}
func (r *CachedTemplateRepository) GetAll() ([]entity.Template, error) {
	return LoadOrFill(r.cache, valueobject.TemplatesToken, r.inner.GetAll, StripTemplateSecrets)
}
func (r *CachedTemplateRepository) afterWrite() error {
	return r.cache.AfterWrite(false, nil, valueobject.TemplatesToken)
}
func (r *CachedTemplateRepository) Create(input *entity.Template) error {
	if err := r.inner.Create(input); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTemplateRepository) Update(templateID uint, newTemplate *entity.Template) error {
	if err := r.inner.Update(templateID, newTemplate); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTemplateRepository) Delete(templateID uint) error {
	if err := r.inner.Delete(templateID); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTemplateRepository) UpdateIsLock(templateID uint, isLock bool) error {
	if err := r.inner.UpdateIsLock(templateID, isLock); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTemplateRepository) UpdateIsDefault(templateID uint, isDefault bool) error {
	if err := r.inner.UpdateIsDefault(templateID, isDefault); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTemplateRepository) Get(templateID uint) (*entity.Template, error) {
	tpl, err := r.inner.Get(templateID)
	if err != nil || tpl == nil {
		return tpl, err
	}
	stripped := StripTemplateSecrets([]entity.Template{*tpl})
	return &stripped[0], nil
}
func (r *CachedTemplateRepository) GetDefault() (*entity.Template, error) {
	tpl, err := r.inner.GetDefault()
	if err != nil || tpl == nil {
		return tpl, err
	}
	stripped := StripTemplateSecrets([]entity.Template{*tpl})
	return &stripped[0], nil
}
func (r *CachedTemplateRepository) GetByUUID(templateUUID uuid.UUID) (*entity.Template, error) {
	tpl, err := r.inner.GetByUUID(templateUUID)
	if err != nil || tpl == nil {
		return tpl, err
	}
	stripped := StripTemplateSecrets([]entity.Template{*tpl})
	return &stripped[0], nil
}

type CachedTopicRepository struct {
	inner repository_interface.TopicRepository
	cache *MasterCache
}

func NewCachedTopicRepository(inner repository_interface.TopicRepository, cache *MasterCache) *CachedTopicRepository {
	return &CachedTopicRepository{inner: inner, cache: cache}
}

func (r *CachedTopicRepository) Create(topic *entity.Topic) error {
	if err := r.inner.Create(topic); err != nil {
		return err
	}
	return r.cache.AfterWrite(false, nil, valueobject.TemplatesToken)
}
