package cache

import (
	"context"
	"encoding/json"
	"sync"
	"testing"

	repomock "growlink/internal/domain/interface/repository/mock"

	"github.com/redis/go-redis/v9"
	"go.uber.org/mock/gomock"
)

type memoryRedis struct {
	mu   sync.Mutex
	data map[string][]byte
}

func newMemoryRedis(t *testing.T) *repomock.MockRedisRepository {
	t.Helper()
	ctrl := gomock.NewController(t)
	mock := repomock.NewMockRedisRepository(ctrl)
	mem := &memoryRedis{data: map[string][]byte{}}

	mock.EXPECT().Set(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(mem.set).AnyTimes()
	mock.EXPECT().IsExists(gomock.Any(), gomock.Any()).
		DoAndReturn(mem.isExists).AnyTimes()
	mock.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(mem.get).AnyTimes()
	mock.EXPECT().Delete(gomock.Any(), gomock.Any()).
		DoAndReturn(mem.delete).AnyTimes()
	return mock
}

func (m *memoryRedis) set(_ context.Context, key string, value any, _ *redis.SetArgs) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = raw
	return nil
}

func (m *memoryRedis) isExists(_ context.Context, key string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.data[key]
	return ok, nil
}

func (m *memoryRedis) get(_ context.Context, key string) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	raw, ok := m.data[key]
	if !ok {
		return nil, redis.Nil
	}
	copied := make([]byte, len(raw))
	copy(copied, raw)
	return copied, nil
}

func (m *memoryRedis) delete(_ context.Context, keys ...string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, key := range keys {
		delete(m.data, key)
	}
	return nil
}
