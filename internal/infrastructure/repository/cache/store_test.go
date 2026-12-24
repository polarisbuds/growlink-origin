package cache

import (
	"context"
	"testing"

	"growlink/internal/domain/valueobject"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cacheRow struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func TestSaveLoad_RestoresDataAndHash(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))
	want := []cacheRow{
		{ID: 1, Name: "alpha"},
		{ID: 2, Name: "beta"},
	}

	hash, err := Save(store, valueobject.RolesToken, want)
	require.NoError(t, err)
	require.NotEmpty(t, hash)

	got, ok := Load[cacheRow](store, valueobject.RolesToken)
	require.True(t, ok)
	assert.Equal(t, want, got.Data)
	assert.Equal(t, hash, got.Hash)
	assert.False(t, got.LastUpdatedAt.IsZero())
	assert.Equal(t, hash, store.Hash(valueobject.RolesToken))
}

func TestLoad_MissWhenKeyAbsent(t *testing.T) {
	store := NewStore(context.Background(), newMemoryRedis(t))

	got, ok := Load[cacheRow](store, valueobject.UsersToken)
	assert.False(t, ok)
	assert.Empty(t, got.Hash)
	assert.Nil(t, got.Data)
}
