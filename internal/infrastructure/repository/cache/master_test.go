package cache

import (
	"context"
	"errors"
	"testing"

	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestLoadOrFill_RedisFailureReturnsLoaderResult(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	redisErr := errors.New("redis unavailable")

	redisRepo.EXPECT().
		IsExists(gomock.Any(), valueobject.RolesToken.String()).
		Return(false, redisErr)
	redisRepo.EXPECT().
		Set(gomock.Any(), valueobject.RolesToken.String(), gomock.Any(), gomock.Any()).
		Return(redisErr)

	master := NewMasterCache(NewStore(context.Background(), redisRepo))
	want := []cacheRow{{ID: 7, Name: "from-db"}}
	loaderCalls := 0

	got, err := LoadOrFill(master, valueobject.RolesToken, func() ([]cacheRow, error) {
		loaderCalls++
		return want, nil
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, want, got)
	assert.Equal(t, 1, loaderCalls)
}

func TestLoadOrFill_CacheHitSkipsLoader(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)
	cached := []cacheRow{{ID: 1, Name: "cached"}}
	_, err := Save(store, valueobject.RolesToken, cached)
	require.NoError(t, err)

	loaderCalls := 0
	got, err := LoadOrFill(master, valueobject.RolesToken, func() ([]cacheRow, error) {
		loaderCalls++
		return []cacheRow{{ID: 99, Name: "db"}}, nil
	}, nil)
	require.NoError(t, err)
	assert.Equal(t, cached, got)
	assert.Equal(t, 0, loaderCalls)
}

func TestMasterCache_Ensure_FillsMissingKeyAndKeepsExistingHash(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)

	existingHash, err := Save(store, valueobject.RolesToken, []cacheRow{{ID: 1, Name: "roles"}})
	require.NoError(t, err)
	require.NotEmpty(t, existingHash)

	usersRefreshCalls := 0
	rolesRefreshCalls := 0
	master.Register(valueobject.UsersToken, func() error {
		usersRefreshCalls++
		_, saveErr := Save(store, valueobject.UsersToken, []cacheRow{{ID: 2, Name: "users"}})
		return saveErr
	})
	master.Register(valueobject.RolesToken, func() error {
		rolesRefreshCalls++
		_, saveErr := Save(store, valueobject.RolesToken, []cacheRow{{ID: 9, Name: "refreshed"}})
		return saveErr
	})

	require.NoError(t, master.Ensure(valueobject.UsersToken, valueobject.RolesToken))
	assert.Equal(t, 1, usersRefreshCalls)
	assert.Equal(t, 0, rolesRefreshCalls)
	assert.NotEmpty(t, store.Hash(valueobject.UsersToken))
	assert.Equal(t, existingHash, store.Hash(valueobject.RolesToken))
}

func TestMasterCache_TxDirty_FlushDirtyDoesNotDropOtherSet(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)

	usersRefreshCalls := 0
	rolesRefreshCalls := 0
	master.Register(valueobject.UsersToken, func() error {
		usersRefreshCalls++
		_, saveErr := Save(store, valueobject.UsersToken, []cacheRow{{ID: 1, Name: "users"}})
		return saveErr
	})
	master.Register(valueobject.RolesToken, func() error {
		rolesRefreshCalls++
		_, saveErr := Save(store, valueobject.RolesToken, []cacheRow{{ID: 2, Name: "roles"}})
		return saveErr
	})

	dirtyA := NewTxDirty()
	dirtyB := NewTxDirty()
	require.NoError(t, master.AfterWrite(true, dirtyA, valueobject.UsersToken))
	require.NoError(t, master.AfterWrite(true, dirtyB, valueobject.RolesToken))

	require.NoError(t, master.FlushDirty(dirtyA))
	assert.Equal(t, 1, usersRefreshCalls)
	assert.Equal(t, 0, rolesRefreshCalls)

	require.NoError(t, master.FlushDirty(dirtyB))
	assert.Equal(t, 1, rolesRefreshCalls)
}

func TestMasterCache_AfterWrite_InTxMarksOnlyGivenDirtySet(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)

	usersRefreshCalls := 0
	master.Register(valueobject.UsersToken, func() error {
		usersRefreshCalls++
		_, saveErr := Save(store, valueobject.UsersToken, []cacheRow{{ID: 1, Name: "users"}})
		return saveErr
	})

	dirtyA := NewTxDirty()
	dirtyB := NewTxDirty()
	require.NoError(t, master.AfterWrite(true, dirtyA, valueobject.UsersToken))

	require.NoError(t, master.FlushDirty(dirtyB))
	assert.Equal(t, 0, usersRefreshCalls)

	require.NoError(t, master.FlushDirty(dirtyA))
	assert.Equal(t, 1, usersRefreshCalls)
}

func TestMasterCache_CombinedHash_MissingKeyReturnsEmpty(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)

	_, err := Save(store, valueobject.UsersToken, []cacheRow{{ID: 1, Name: "users"}})
	require.NoError(t, err)

	got, err := master.CombinedHash(valueobject.UsersToken, valueobject.RolesToken)
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestMasterCache_CombinedHash_JoinsHashes(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	master := NewMasterCache(store)

	usersHash, err := Save(store, valueobject.UsersToken, []cacheRow{{ID: 1, Name: "users"}})
	require.NoError(t, err)
	rolesHash, err := Save(store, valueobject.RolesToken, []cacheRow{{ID: 2, Name: "roles"}})
	require.NoError(t, err)
	require.NotEmpty(t, usersHash)
	require.NotEmpty(t, rolesHash)

	got, err := master.CombinedHash(valueobject.UsersToken, valueobject.RolesToken)
	require.NoError(t, err)
	assert.Equal(t, usersHash+":"+rolesHash, got)
}
