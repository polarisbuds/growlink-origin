package cache

import (
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"
)

type CachedDepartmentMemberRepository struct {
	inner repository_interface.DepartmentMemberRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func (r *CachedDepartmentMemberRepository) BindDirty(dirty *TxDirty) *CachedDepartmentMemberRepository {
	r.dirty = dirty
	return r
}

func NewCachedDepartmentMemberRepository(inner repository_interface.DepartmentMemberRepository, cache *MasterCache, inTx bool) *CachedDepartmentMemberRepository {
	repo := &CachedDepartmentMemberRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.DepartmentMembersToken, repo.refresh)
	}
	return repo
}

func (r *CachedDepartmentMemberRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.DepartmentMembersToken, rows)
	return err
}

func (r *CachedDepartmentMemberRepository) GetAll() ([]entity.DepartmentMember, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.DepartmentMembersToken, r.inner.GetAll, nil)
}

func (r *CachedDepartmentMemberRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.DepartmentMembersToken)
}
func (r *CachedDepartmentMemberRepository) ReplaceByDepartment(departmentID uint, members []entity.DepartmentMember) error {
	if err := r.inner.ReplaceByDepartment(departmentID, members); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentMemberRepository) ReplaceByUser(userID uint, member entity.DepartmentMember) error {
	if err := r.inner.ReplaceByUser(userID, member); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentMemberRepository) SyncUserDepartments(userID uint, rows []entity.DepartmentMember) error {
	if err := r.inner.SyncUserDepartments(userID, rows); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentMemberRepository) GetByDepartmentID(departmentID uint) ([]entity.DepartmentMember, error) {
	rows, err := r.inner.GetByDepartmentID(departmentID)
	if err != nil {
		return nil, err
	}
	return stripDepartmentMembers(rows), nil
}
func (r *CachedDepartmentMemberRepository) GetByDepartmentIDUnscoped(departmentID uint) ([]entity.DepartmentMember, error) {
	return r.inner.GetByDepartmentIDUnscoped(departmentID)
}
func (r *CachedDepartmentMemberRepository) GetByDepartmentIDs(departmentIDs []uint) (map[uint][]entity.DepartmentMember, error) {
	return r.inner.GetByDepartmentIDs(departmentIDs)
}
func (r *CachedDepartmentMemberRepository) GetByDepartmentIDsUnscoped(departmentIDs []uint) (map[uint][]entity.DepartmentMember, error) {
	return r.inner.GetByDepartmentIDsUnscoped(departmentIDs)
}
func (r *CachedDepartmentMemberRepository) GetByUserIDsUnscoped(userIDs []uint) (map[uint][]entity.DepartmentMember, error) {
	return r.inner.GetByUserIDsUnscoped(userIDs)
}
func (r *CachedDepartmentMemberRepository) GetByDepartmentUUIDs(departmentUUIDs []string) (map[string][]entity.DepartmentMember, error) {
	return r.inner.GetByDepartmentUUIDs(departmentUUIDs)
}
func (r *CachedDepartmentMemberRepository) GetByUserID(userID uint) ([]entity.DepartmentMember, error) {
	return r.inner.GetByUserID(userID)
}
func (r *CachedDepartmentMemberRepository) GetByUserIDs(userIDs []uint) (map[uint][]entity.DepartmentMember, error) {
	return r.inner.GetByUserIDs(userIDs)
}

type CachedTeamMemberRepository struct {
	inner repository_interface.TeamMemberRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func (r *CachedTeamMemberRepository) BindDirty(dirty *TxDirty) *CachedTeamMemberRepository {
	r.dirty = dirty
	return r
}

func NewCachedTeamMemberRepository(inner repository_interface.TeamMemberRepository, cache *MasterCache, inTx bool) *CachedTeamMemberRepository {
	repo := &CachedTeamMemberRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.TeamMembersToken, repo.refresh)
	}
	return repo
}

func (r *CachedTeamMemberRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.TeamMembersToken, StripTeamMemberSecrets(rows))
	return err
}

func (r *CachedTeamMemberRepository) GetAll() ([]entity.TeamMember, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.TeamMembersToken, r.inner.GetAll, StripTeamMemberSecrets)
}
func (r *CachedTeamMemberRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.TeamMembersToken)
}
func (r *CachedTeamMemberRepository) Create(teamID, memberID uint, isReader bool) error {
	if err := r.inner.Create(teamID, memberID, isReader); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTeamMemberRepository) Update(teamMemberID uint, member *entity.TeamMember) error {
	if err := r.inner.Update(teamMemberID, member); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTeamMemberRepository) Delete(teamMemberID uint) error {
	if err := r.inner.Delete(teamMemberID); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedTeamMemberRepository) GetByTeamID(teamID uint) ([]entity.TeamMember, error) {
	return r.inner.GetByTeamID(teamID)
}
func (r *CachedTeamMemberRepository) GetByTeamIDs(teamIDs []uint) (map[uint][]entity.TeamMember, error) {
	return r.inner.GetByTeamIDs(teamIDs)
}
func (r *CachedTeamMemberRepository) GetByMemberID(memberID uint) ([]entity.TeamMember, error) {
	return r.inner.GetByMemberID(memberID)
}
func (r *CachedTeamMemberRepository) GetByMemberIDs(memberIDs []uint) (map[uint][]entity.TeamMember, error) {
	return r.inner.GetByMemberIDs(memberIDs)
}
func (r *CachedTeamMemberRepository) GetByMemberIDsUnscoped(memberIDs []uint) (map[uint][]entity.TeamMember, error) {
	return r.inner.GetByMemberIDsUnscoped(memberIDs)
}

type CachedDepartmentHierarchyRepository struct {
	inner repository_interface.DepartmentHierarchyRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func (r *CachedDepartmentHierarchyRepository) BindDirty(dirty *TxDirty) *CachedDepartmentHierarchyRepository {
	r.dirty = dirty
	return r
}

func NewCachedDepartmentHierarchyRepository(inner repository_interface.DepartmentHierarchyRepository, cache *MasterCache, inTx bool) *CachedDepartmentHierarchyRepository {
	repo := &CachedDepartmentHierarchyRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.DepartmentHierarchiesToken, repo.refresh)
	}
	return repo
}

func (r *CachedDepartmentHierarchyRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.DepartmentHierarchiesToken, rows)
	return err
}
func (r *CachedDepartmentHierarchyRepository) GetAll() ([]entity.DepartmentHierarchy, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.DepartmentHierarchiesToken, r.inner.GetAll, nil)
}
func (r *CachedDepartmentHierarchyRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.DepartmentHierarchiesToken)
}
func (r *CachedDepartmentHierarchyRepository) Create(parentDepartmentID, childDepartmentID uint) error {
	if err := r.inner.Create(parentDepartmentID, childDepartmentID); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentHierarchyRepository) Delete(id uint) error {
	if err := r.inner.Delete(id); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentHierarchyRepository) Deletes(ids []uint) error {
	if err := r.inner.Deletes(ids); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentHierarchyRepository) Update(id uint, hierarchy entity.DepartmentHierarchy) error {
	if err := r.inner.Update(id, hierarchy); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentHierarchyRepository) DeleteByParentDepartmentID(parentDepartmentID uint) error {
	if err := r.inner.DeleteByParentDepartmentID(parentDepartmentID); err != nil {
		return err
	}
	return r.afterWrite()
}
func (r *CachedDepartmentHierarchyRepository) GetByParentDepartmentID(parentDepartmentID uint) ([]entity.DepartmentHierarchy, error) {
	return r.inner.GetByParentDepartmentID(parentDepartmentID)
}
func (r *CachedDepartmentHierarchyRepository) GetByChildDepartmentID(childDepartmentID uint) ([]entity.DepartmentHierarchy, error) {
	return r.inner.GetByChildDepartmentID(childDepartmentID)
}
func (r *CachedDepartmentHierarchyRepository) GetByChildDepartmentIDs(childDepartmentID []uint) ([]entity.DepartmentHierarchy, error) {
	return r.inner.GetByChildDepartmentIDs(childDepartmentID)
}
