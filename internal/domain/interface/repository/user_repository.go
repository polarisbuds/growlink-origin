package repository_interface

//go:generate go tool mockgen -typed -source=$GOFILE -destination=mock/mock_$GOFILE -package=mock

import (
	"growlink/internal/domain/entity"

	"github.com/google/uuid"
)

type UserRepository interface {
	GetByID(id uint) (*entity.User, error)
	GetByUUID(userUUID uuid.UUID) (*entity.User, error)
	GetDeleteUserByUUID(userUUID uuid.UUID) (*entity.User, error)
	GetByUUIDs(userUUIDs []string) ([]entity.User, error)
	AttachImageBase64(user *entity.User)
	GetByEmail(email string) (*entity.User, error)
	GetByEmails(emails []string) ([]entity.User, error)
	GetByNames(names []string) ([]entity.User, error)
	GetByIDs(ids []uint) ([]entity.User, error)
	GetActiveUsersByIDs(ids []uint) ([]entity.User, error)
	GetByDepartmentID(departmentID uint) ([]entity.User, error)
	GetAll() ([]entity.User, error)
	OnlyPeriodicallySyncGetLDAPUsers() ([]entity.User, error)
	GetByFilter(textQ string, hasDepartmentFilter bool, departmentMemberUUIDs []string, suspended *bool, deletedOnly bool) (filteredUsers []entity.User, err error)
	SetSuspendedByIDs(ids []uint, suspended bool) error
	SetAuthorityByIDs(ids []uint, authority int) error
	SetSystemRoleByIDs(ids []uint, systemRole int) error
	Create(user *entity.User) error
	UpdateByID(user *entity.User) error
	UpdateColumns(id uint, columns map[string]any) error
	ClearDeletedUserImageURI(id uint) error
	SoftDeleteByID(id uint) error
}
