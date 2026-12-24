package redis_usecase_test

import (
	"context"
	"testing"

	"growlink/internal/application/usecase/redis_usecase"
	repomock "growlink/internal/domain/interface/repository/mock"
	"growlink/internal/domain/valueobject"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestTableTokenUsecase_CheckHash_Match(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	key := valueobject.UsersToken.String()

	redisRepo.EXPECT().IsExists(gomock.Any(), key).Return(true, nil)
	redisRepo.EXPECT().Get(gomock.Any(), key).Return([]byte(`{"hash":"abc123"}`), nil)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	matched, current, err := uc.CheckHash(context.Background(), "abc123", valueobject.UsersToken)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Equal(t, "abc123", current)
}

func TestTableTokenUsecase_CheckHash_Mismatch(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	key := valueobject.UsersToken.String()

	redisRepo.EXPECT().IsExists(gomock.Any(), key).Return(true, nil)
	redisRepo.EXPECT().Get(gomock.Any(), key).Return([]byte(`{"hash":"abc123"}`), nil)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	matched, current, err := uc.CheckHash(context.Background(), "other-hash", valueobject.UsersToken)
	require.NoError(t, err)
	assert.False(t, matched)
	assert.Equal(t, "abc123", current)
}

func TestTableTokenUsecase_CheckHash_CacheMissReturnsEmptyHash(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)

	redisRepo.EXPECT().
		IsExists(gomock.Any(), valueobject.UsersToken.String()).
		Return(false, nil)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	matched, current, err := uc.CheckHash(context.Background(), "abc123", valueobject.UsersToken)
	require.NoError(t, err)
	assert.False(t, matched)
	assert.Empty(t, current)
}

func TestTableTokenUsecase_CombinedHash_JoinsHashes(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	usersKey := valueobject.UsersToken.String()
	rolesKey := valueobject.RolesToken.String()

	redisRepo.EXPECT().IsExists(gomock.Any(), usersKey).Return(true, nil)
	redisRepo.EXPECT().Get(gomock.Any(), usersKey).Return([]byte(`{"hash":"user-hash"}`), nil)
	redisRepo.EXPECT().IsExists(gomock.Any(), rolesKey).Return(true, nil)
	redisRepo.EXPECT().Get(gomock.Any(), rolesKey).Return([]byte(`{"hash":"role-hash"}`), nil)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	got, err := uc.CombinedHash(context.Background(), valueobject.UsersToken, valueobject.RolesToken)
	require.NoError(t, err)
	assert.Equal(t, "user-hash:role-hash", got)
}

func TestTableTokenUsecase_CombinedHash_MissingKeyReturnsEmpty(t *testing.T) {
	ctrl := gomock.NewController(t)
	redisRepo := repomock.NewMockRedisRepository(ctrl)
	usersKey := valueobject.UsersToken.String()
	rolesKey := valueobject.RolesToken.String()

	redisRepo.EXPECT().IsExists(gomock.Any(), usersKey).Return(true, nil)
	redisRepo.EXPECT().Get(gomock.Any(), usersKey).Return([]byte(`{"hash":"user-hash"}`), nil)
	redisRepo.EXPECT().IsExists(gomock.Any(), rolesKey).Return(false, nil)

	uc := redis_usecase.NewTableTokenUsecase(redisRepo)
	got, err := uc.CombinedHash(context.Background(), valueobject.UsersToken, valueobject.RolesToken)
	require.NoError(t, err)
	assert.Empty(t, got)
}
