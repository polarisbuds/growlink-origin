package cache

import (
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
)

type CachedDepartmentRepository struct {
	inner repository_interface.DepartmentRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func (r *CachedDepartmentRepository) BindDirty(dirty *TxDirty) *CachedDepartmentRepository {
	r.dirty = dirty
	return r
}

func NewCachedDepartmentRepository(inner repository_interface.DepartmentRepository, cache *MasterCache, inTx bool) *CachedDepartmentRepository {
	repo := &CachedDepartmentRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.DepartmentsToken, repo.refresh)
	}
	return repo
}

func (r *CachedDepartmentRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.DepartmentsToken, rows)
	return err
}

func (r *CachedDepartmentRepository) GetAll() ([]entity.Department, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.DepartmentsToken, r.inner.GetAll, nil)
}

func (r *CachedDepartmentRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.DepartmentsToken)
}

func (r *CachedDepartmentRepository) Create(department *entity.Department) error {
	if err := r.inner.Create(department); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentRepository) UpdateByID(department *entity.Department) error {
	if err := r.inner.UpdateByID(department); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentRepository) UpdateHeadUserID(id, headUserID uint) error {
	if err := r.inner.UpdateHeadUserID(id, headUserID); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentRepository) Delete(id uint) error {
	if err := r.inner.Delete(id); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentRepository) GetByID(id uint) (*entity.Department, error) {
	return r.inner.GetByID(id)
}
func (r *CachedDepartmentRepository) GetByIDs(ids []uint) ([]entity.Department, error) {
	rows, err := r.inner.GetByIDs(ids)
	if err != nil {
		return nil, err
	}
	return StripDepartmentSecrets(rows), nil
}
func (r *CachedDepartmentRepository) GetByName(name string) (*entity.Department, error) {
	return r.inner.GetByName(name)
}
func (r *CachedDepartmentRepository) GetByUUID(deptUUID uuid.UUID) (*entity.Department, error) {
	return r.inner.GetByUUID(deptUUID)
}
func (r *CachedDepartmentRepository) GetByUUIDs(deptUUIDs []string) ([]entity.Department, error) {
	rows, err := r.inner.GetByUUIDs(deptUUIDs)
	if err != nil {
		return nil, err
	}
	return StripDepartmentSecrets(rows), nil
}

type CachedTeamRepository struct {
	inner repository_interface.TeamRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func (r *CachedTeamRepository) BindDirty(dirty *TxDirty) *CachedTeamRepository {
	r.dirty = dirty
	return r
}

func NewCachedTeamRepository(inner repository_interface.TeamRepository, cache *MasterCache, inTx bool) *CachedTeamRepository {
	repo := &CachedTeamRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.TeamsToken, repo.refresh)
	}
	return repo
}

func (r *CachedTeamRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.TeamsToken, rows)
	return err
}

func (r *CachedTeamRepository) GetAll() ([]entity.Team, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.TeamsToken, r.inner.GetAll, nil)
}

func (r *CachedTeamRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.TeamsToken)
}
func (r *CachedTeamRepository) Create(team *entity.Team) error {
	if err := r.inner.Create(team); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTeamRepository) UpdateByID(team *entity.Team) error {
	if err := r.inner.UpdateByID(team); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTeamRepository) Delete(id uint) error {
	if err := r.inner.Delete(id); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTeamRepository) GetByID(id uint) (*entity.Team, error) { return r.inner.GetByID(id) }
func (r *CachedTeamRepository) GetByIDs(ids []uint) ([]entity.Team, error) {
	return r.inner.GetByIDs(ids)
}
func (r *CachedTeamRepository) GetByUUID(teamUUID uuid.UUID) (*entity.Team, error) {
	return r.inner.GetByUUID(teamUUID)
}
func (r *CachedTeamRepository) GetByUUIDs(teamUUIDs []string) ([]entity.Team, error) {
	rows, err := r.inner.GetByUUIDs(teamUUIDs)
	if err != nil {
		return nil, err
	}
	return stripTeams(rows), nil
}
func (r *CachedTeamRepository) GetByDepartmentID(departmentID uint) ([]entity.Team, error) {
	return r.inner.GetByDepartmentID(departmentID)
}
