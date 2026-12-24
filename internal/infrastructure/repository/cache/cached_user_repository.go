package cache

import (
	"growlink/internal/domain/entity"
	repository_interface "growlink/internal/domain/interface/repository"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
)

type CachedUserRepository struct {
	inner repository_interface.UserRepository
	cache *MasterCache
	inTx  bool
	dirty *TxDirty
}

func NewCachedUserRepository(inner repository_interface.UserRepository, cache *MasterCache, inTx bool) *CachedUserRepository {
	repo := &CachedUserRepository{inner: inner, cache: cache, inTx: inTx}
	if cache != nil && !inTx {
		cache.Register(valueobject.UsersToken, repo.refresh)
	}
	return repo
}

func (r *CachedUserRepository) BindDirty(dirty *TxDirty) *CachedUserRepository {
	r.dirty = dirty
	return r
}

func (r *CachedUserRepository) refresh() error {
	rows, err := r.inner.GetAll()
	if err != nil {
		return err
	}
	_, err = Save(r.cache.Store(), valueobject.UsersToken, StripUserSecrets(rows))
	return err
}

func (r *CachedUserRepository) GetAll() ([]entity.User, error) {
	if r.inTx {
		return r.inner.GetAll()
	}
	return LoadOrFill(r.cache, valueobject.UsersToken, r.inner.GetAll, StripUserSecrets)
}

func (r *CachedUserRepository) GetByUUID(userUUID uuid.UUID) (*entity.User, error) {
	return r.inner.GetByUUID(userUUID)
}

func (r *CachedUserRepository) afterWrite() error {
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.UsersToken)
}

func (r *CachedUserRepository) Create(user *entity.User) error {
	if err := r.inner.Create(user); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) UpdateByID(user *entity.User) error {
	if err := r.inner.UpdateByID(user); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) UpdateColumns(id uint, columns map[string]any) error {
	if err := r.inner.UpdateColumns(id, columns); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) SoftDeleteByID(id uint) error {
	if err := r.inner.SoftDeleteByID(id); err != nil {
		return err
	}
	return r.cache.AfterWrite(r.inTx, r.dirty, valueobject.UsersToken, valueobject.DepartmentMembersToken, valueobject.TeamMembersToken, valueobject.DepartmentsToken)
}

func (r *CachedUserRepository) SetSuspendedByIDs(ids []uint, suspended bool) error {
	if err := r.inner.SetSuspendedByIDs(ids, suspended); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) SetAuthorityByIDs(ids []uint, authority int) error {
	if err := r.inner.SetAuthorityByIDs(ids, authority); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) SetSystemRoleByIDs(ids []uint, systemRole int) error {
	if err := r.inner.SetSystemRoleByIDs(ids, systemRole); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) ClearDeletedUserImageURI(id uint) error {
	if err := r.inner.ClearDeletedUserImageURI(id); err != nil {
		return err
	}
	return r.afterWrite()
}

func (r *CachedUserRepository) GetByID(id uint) (*entity.User, error) {
	return r.inner.GetByID(id)
}
func (r *CachedUserRepository) GetDeleteUserByUUID(userUUID uuid.UUID) (*entity.User, error) {
	return r.inner.GetDeleteUserByUUID(userUUID)
}
func (r *CachedUserRepository) GetByUUIDs(userUUIDs []string) ([]entity.User, error) {
	return r.inner.GetByUUIDs(userUUIDs)
}
func (r *CachedUserRepository) AttachImageBase64(user *entity.User) { r.inner.AttachImageBase64(user) }
func (r *CachedUserRepository) GetByEmail(email string) (*entity.User, error) {
	return r.inner.GetByEmail(email)
}
func (r *CachedUserRepository) GetByEmails(emails []string) ([]entity.User, error) {
	return r.inner.GetByEmails(emails)
}
func (r *CachedUserRepository) GetByNames(names []string) ([]entity.User, error) {
	return r.inner.GetByNames(names)
}
func (r *CachedUserRepository) GetByIDs(ids []uint) ([]entity.User, error) {
	return r.inner.GetByIDs(ids)
}
func (r *CachedUserRepository) GetActiveUsersByIDs(ids []uint) ([]entity.User, error) {
	return r.inner.GetActiveUsersByIDs(ids)
}
func (r *CachedUserRepository) GetByDepartmentID(departmentID uint) ([]entity.User, error) {
	return r.inner.GetByDepartmentID(departmentID)
}
func (r *CachedUserRepository) OnlyPeriodicallySyncGetLDAPUsers() ([]entity.User, error) {
	return r.inner.OnlyPeriodicallySyncGetLDAPUsers()
}
func (r *CachedUserRepository) GetByFilter(textQ string, hasDepartmentFilter bool, departmentMemberUUIDs []string, suspended *bool, deletedOnly bool) ([]entity.User, error) {
	if r.inTx || deletedOnly {
		return r.inner.GetByFilter(textQ, hasDepartmentFilter, departmentMemberUUIDs, suspended, deletedOnly)
	}
	users, err := r.GetAll()
	if err != nil {
		return r.inner.GetByFilter(textQ, hasDepartmentFilter, departmentMemberUUIDs, suspended, deletedOnly)
	}
	return filterCachedUsers(users, textQ, hasDepartmentFilter, departmentMemberUUIDs, suspended), nil
}
