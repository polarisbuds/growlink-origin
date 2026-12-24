package cache

import (
	"context"
	"testing"

	"growlink/internal/domain/entity"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRoleRepository struct {
	getAllCalls int
	roles       []entity.Role
}

func (s *stubRoleRepository) GetAll() ([]entity.Role, error) {
	s.getAllCalls++
	return s.roles, nil
}

func (s *stubRoleRepository) GetByUUID(uuid.UUID) (*entity.Role, error) {
	return nil, nil
}

func (s *stubRoleRepository) GetByUUIDs([]string) ([]entity.Role, error) {
	return nil, nil
}

func (s *stubRoleRepository) GetByName(string) (*entity.Role, error) {
	return nil, nil
}

func (s *stubRoleRepository) Create(*entity.Role) error {
	return nil
}

func (s *stubRoleRepository) Update(*entity.Role) error {
	return nil
}

func (s *stubRoleRepository) Delete(uint) error {
	return nil
}

func (s *stubRoleRepository) CountMembersByRoleID(uint) (int64, error) {
	return 0, nil
}

func TestCachedRoleRepository_GetAll_CacheHitDoesNotCallInner(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)
	cached := []entity.Role{
		{UUID: uuid.MustParse("11111111-1111-1111-1111-111111111111"), Name: "cached-role"},
	}
	_, err := Save(store, valueobject.RolesToken, cached)
	require.NoError(t, err)

	inner := &stubRoleRepository{
		roles: []entity.Role{
			{UUID: uuid.MustParse("22222222-2222-2222-2222-222222222222"), Name: "db-role"},
		},
	}
	repo := NewCachedRoleRepository(inner, master, false)

	got, err := repo.GetAll()
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, cached[0].Name, got[0].Name)
	assert.Equal(t, cached[0].UUID, got[0].UUID)
	assert.Equal(t, 0, inner.getAllCalls)
}
