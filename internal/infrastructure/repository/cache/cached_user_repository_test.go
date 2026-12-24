package cache

import (
	"context"
	"testing"

	"growlink/internal/domain/entity"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCachedUserRepository_GetByUUID_DelegatesToInner(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)
	userUUID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	cached := []entity.User{
		{UUID: userUUID, Name: "cached-shape", Email: "cached@example.com"},
	}
	_, err := Save(store, valueobject.UsersToken, cached)
	require.NoError(t, err)

	innerUser := &entity.User{UUID: userUUID, Name: "from-inner", Email: "inner@example.com"}
	ctrl := gomock.NewController(t)
	inner := repomock.NewMockUserRepository(ctrl)
	inner.EXPECT().GetByUUID(userUUID).Return(innerUser, nil)

	repo := NewCachedUserRepository(inner, master, false)
	got, err := repo.GetByUUID(userUUID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, innerUser.Name, got.Name)
	assert.Equal(t, innerUser.Email, got.Email)
	assert.NotEqual(t, cached[0].Name, got.Name)
}

func TestCachedUserRepository_GetByFilter_CaseSensitiveColumns(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)
	cached := []entity.User{
		{
			UUID:  uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
			Name:  "Owner",
			Email: "boss@example.com",
		},
		{
			UUID:  uuid.MustParse("eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"),
			Name:  "owner",
			Email: "staff@example.com",
		},
	}
	_, err := Save(store, valueobject.UsersToken, cached)
	require.NoError(t, err)

	ctrl := gomock.NewController(t)
	inner := repomock.NewMockUserRepository(ctrl)
	repo := NewCachedUserRepository(inner, master, false)

	got, err := repo.GetByFilter("owner", false, nil, nil, false)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "owner", got[0].Name)

	got, err = repo.GetByFilter("OWNER", false, nil, nil, false)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, "owner", got[0].Name)
}

func TestCachedUserRepository_GetByFilter_DeletedOnlyGoesToInner(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)
	cached := []entity.User{
		{
			UUID:  uuid.MustParse("cccccccc-cccc-cccc-cccc-cccccccccccc"),
			Name:  "cached-user",
			Email: "cached@example.com",
		},
	}
	_, err := Save(store, valueobject.UsersToken, cached)
	require.NoError(t, err)

	innerUsers := []entity.User{
		{
			UUID:  uuid.MustParse("dddddddd-dddd-dddd-dddd-dddddddddddd"),
			Name:  "deleted-user",
			Email: "deleted@example.com",
		},
	}
	ctrl := gomock.NewController(t)
	inner := repomock.NewMockUserRepository(ctrl)
	inner.EXPECT().
		GetByFilter("owner", false, []string(nil), (*bool)(nil), true).
		Return(innerUsers, nil)

	repo := NewCachedUserRepository(inner, master, false)
	got, err := repo.GetByFilter("owner", false, nil, nil, true)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, innerUsers[0].Name, got[0].Name)
	assert.Equal(t, innerUsers[0].UUID, got[0].UUID)
}
