package api

import (
	"fmt"
	"testing"

	"growlink/internal/application/usecase/redis_usecase"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestAttachTableHash_EnsureFillsMissingHash(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	key := valueobject.UsersToken.String()

	gomock.InOrder(
		redisRepo.EXPECT().IsExists(gomock.Any(), key).Return(false, nil),
		redisRepo.EXPECT().IsExists(gomock.Any(), key).Return(true, nil),
		redisRepo.EXPECT().Get(gomock.Any(), key).Return([]byte(`{"hash":"filled-hash"}`), nil),
	)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	ensureCalls := 0
	uc.SetEnsure(func(keys ...valueobject.TableTokenKey) error {
		ensureCalls++
		require.Equal(t, []valueobject.TableTokenKey{valueobject.UsersToken}, keys)
		return nil
	})

	h := New(Deps{TableCache: uc})
	c := newEchoGET("/api/v1/management/users")
	h.attachTableHash(c, valueobject.UsersToken)

	assert.Equal(t, 1, ensureCalls)
	assert.Equal(t, "filled-hash", c.Response().Header().Get(tableHashHeader))
}

func TestAttachTableHash_CacheHitSkipsEnsure(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	key := valueobject.UsersToken.String()

	redisRepo.EXPECT().IsExists(gomock.Any(), key).Return(true, nil)
	redisRepo.EXPECT().Get(gomock.Any(), key).Return([]byte(`{"hash":"cached-hash"}`), nil)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	uc.SetEnsure(func(...valueobject.TableTokenKey) error {
		t.Fatal("Ensure should not run on cache hit")
		return nil
	})

	h := New(Deps{TableCache: uc})
	c := newEchoGET("/api/v1/management/users")
	h.attachTableHash(c, valueobject.UsersToken)

	assert.Equal(t, "cached-hash", c.Response().Header().Get(tableHashHeader))
}

func TestLoadStableMaster_ReloadsWhenHashChangesBetweenSnapshots(t *testing.T) {
	uc := redis_usecase.NewTableTokenUsecase(nil)
	hashCalls := 0
	uc.SetCombinedHash(func(keys ...valueobject.TableTokenKey) (string, error) {
		hashCalls++
		require.Equal(t, []valueobject.TableTokenKey{valueobject.UsersToken}, keys)
		if hashCalls == 1 {
			return "hash-before", nil
		}
		return "hash-after", nil
	})

	h := New(Deps{TableCache: uc})
	c := newEchoGET("/api/v1/management/users")
	loadCalls := 0
	payloads := []string{"payload-1", "payload-2"}
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.UsersToken}, func() (any, error) {
		require.Less(t, loadCalls, len(payloads))
		got := payloads[loadCalls]
		loadCalls++
		return got, nil
	})
	require.NoError(t, err)
	assert.Equal(t, 2, loadCalls)
	assert.Equal(t, 4, hashCalls)
	assert.Equal(t, "payload-2", payload)
	assert.Equal(t, "hash-after", c.Response().Header().Get(tableHashHeader))
}

func TestLoadStableMaster_SetsHeaderToHashAfterLoad(t *testing.T) {
	uc := redis_usecase.NewTableTokenUsecase(nil)
	hashCalls := 0
	uc.SetCombinedHash(func(keys ...valueobject.TableTokenKey) (string, error) {
		hashCalls++
		require.Equal(t, []valueobject.TableTokenKey{valueobject.UsersToken}, keys)
		if hashCalls <= 2 {
			return "hash-stable-across-load", nil
		}
		return "hash-newer-after-change", nil
	})

	h := New(Deps{TableCache: uc})
	c := newEchoGET("/api/v1/management/users")
	loadCalls := 0
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.UsersToken}, func() (any, error) {
		loadCalls++
		return "loaded", nil
	})
	require.NoError(t, err)
	assert.Equal(t, 1, loadCalls)
	assert.Equal(t, 2, hashCalls)
	assert.Equal(t, "loaded", payload)
	assert.Equal(t, "hash-stable-across-load", c.Response().Header().Get(tableHashHeader))
}

func TestLoadStableMaster_OmitsHeaderWhenHashKeepsChanging(t *testing.T) {
	uc := redis_usecase.NewTableTokenUsecase(nil)
	hashCalls := 0
	uc.SetCombinedHash(func(keys ...valueobject.TableTokenKey) (string, error) {
		hashCalls++
		require.Equal(t, []valueobject.TableTokenKey{valueobject.UsersToken}, keys)
		return fmt.Sprintf("hash-%d", hashCalls), nil
	})

	h := New(Deps{TableCache: uc})
	c := newEchoGET("/api/v1/management/users")
	loadCalls := 0
	payload, err := h.loadStableMaster(c, []valueobject.TableTokenKey{valueobject.UsersToken}, func() (any, error) {
		loadCalls++
		return fmt.Sprintf("payload-%d", loadCalls), nil
	})
	require.NoError(t, err)
	assert.Equal(t, 3, loadCalls)
	assert.Equal(t, 6, hashCalls)
	assert.Equal(t, "payload-3", payload)
	assert.Empty(t, c.Response().Header().Get(tableHashHeader))
}
