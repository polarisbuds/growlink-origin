package cache

import (
	"log/slog"
	"strings"
	"sync"

	"growlink/internal/domain/valueobject"
)

type TxDirty struct {
	mu   sync.Mutex
	keys map[valueobject.TableTokenKey]struct{}
}

func NewTxDirty() *TxDirty {
	return &TxDirty{keys: map[valueobject.TableTokenKey]struct{}{}}
}

func (d *TxDirty) mark(keys ...valueobject.TableTokenKey) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, key := range keys {
		d.keys[key] = struct{}{}
	}
}

func (d *TxDirty) take() []valueobject.TableTokenKey {
	if d == nil {
		return nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	keys := make([]valueobject.TableTokenKey, 0, len(d.keys))
	for key := range d.keys {
		keys = append(keys, key)
	}
	d.keys = map[valueobject.TableTokenKey]struct{}{}
	return keys
}

type MasterCache struct {
	store      *Store
	mu         sync.Mutex
	ioMu       sync.Mutex
	refreshers map[valueobject.TableTokenKey]func() error
}

func NewMasterCache(store *Store) *MasterCache {
	return &MasterCache{
		store:      store,
		refreshers: map[valueobject.TableTokenKey]func() error{},
	}
}

func (m *MasterCache) Store() *Store {
	if m == nil {
		return nil
	}
	return m.store
}

func (m *MasterCache) Register(key valueobject.TableTokenKey, refresh func() error) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.refreshers[key] = refresh
}

func LoadOrFill[T any](m *MasterCache, key valueobject.TableTokenKey, loader func() ([]T, error), sanitize func([]T) []T) ([]T, error) {
	if m != nil {
		m.ioMu.Lock()
		defer m.ioMu.Unlock()
		if cached, ok := Load[T](m.store, key); ok {
			if sanitize != nil {
				return sanitize(cached.Data), nil
			}
			return cached.Data, nil
		}
	}
	rows, err := loader()
	if err != nil {
		return nil, err
	}
	if sanitize != nil {
		rows = sanitize(rows)
	}
	if m != nil {
		if _, saveErr := Save(m.store, key, rows); saveErr != nil {
			slog.Warn("TableCacheの充填に失敗しました", "key", key.String(), "err", saveErr)
		}
	}
	return rows, nil
}

func (m *MasterCache) AfterWrite(inTx bool, dirty *TxDirty, keys ...valueobject.TableTokenKey) error {
	if m == nil {
		return nil
	}
	if inTx {
		dirty.mark(keys...)
		return nil
	}
	return m.Refresh(keys...)
}

func (m *MasterCache) FlushDirty(dirty *TxDirty) error {
	if m == nil {
		return nil
	}
	keys := dirty.take()
	if len(keys) == 0 {
		return nil
	}
	return m.Refresh(keys...)
}

func (m *MasterCache) CombinedHash(keys ...valueobject.TableTokenKey) (string, error) {
	if m == nil {
		return "", nil
	}
	m.ioMu.Lock()
	defer m.ioMu.Unlock()
	parts := make([]string, len(keys))
	for idx, key := range keys {
		hash := m.store.Hash(key)
		if hash == "" {
			return "", nil
		}
		parts[idx] = hash
	}
	return strings.Join(parts, ":"), nil
}

func (m *MasterCache) Ensure(keys ...valueobject.TableTokenKey) error {
	if m == nil {
		return nil
	}
	m.ioMu.Lock()
	defer m.ioMu.Unlock()
	for _, key := range keys {
		if m.store.Hash(key) != "" {
			continue
		}
		if err := m.refreshOne(key); err != nil {
			slog.Warn("TableCacheの充填に失敗しました", "key", key.String(), "err", err)
		}
	}
	return nil
}

func (m *MasterCache) Refresh(keys ...valueobject.TableTokenKey) error {
	if m == nil {
		return nil
	}
	m.ioMu.Lock()
	defer m.ioMu.Unlock()
	related := expandRelatedKeys(keys)
	for _, key := range related {
		if err := m.refreshOne(key); err != nil {
			m.store.Delete(related...)
			slog.Warn("TableCacheの更新に失敗したためキーを削除しました", "key", key.String(), "err", err)
			return nil
		}
	}
	return nil
}

func (m *MasterCache) RefreshAll() error {
	return m.Refresh(masterCacheKeys()...)
}

func (m *MasterCache) refreshOne(key valueobject.TableTokenKey) error {
	m.mu.Lock()
	refresh := m.refreshers[key]
	m.mu.Unlock()
	if refresh == nil {
		return nil
	}
	return refresh()
}

func masterCacheKeys() []valueobject.TableTokenKey {
	return []valueobject.TableTokenKey{
		valueobject.UsersToken,
		valueobject.DepartmentsToken,
		valueobject.DepartmentMembersToken,
		valueobject.DepartmentHierarchiesToken,
		valueobject.TeamsToken,
		valueobject.TeamMembersToken,
		valueobject.RolesToken,
		valueobject.TemplatesToken,
		valueobject.SystemSettingsToken,
		valueobject.LineWorksMessageSettingsToken,
	}
}

func expandRelatedKeys(keys []valueobject.TableTokenKey) []valueobject.TableTokenKey {
	seen := map[valueobject.TableTokenKey]struct{}{}
	out := make([]valueobject.TableTokenKey, 0, len(keys)+4)
	add := func(key valueobject.TableTokenKey) {
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, key)
	}
	for _, key := range keys {
		add(key)
		for _, related := range relatedKeys(key) {
			add(related)
		}
	}
	return out
}

func relatedKeys(key valueobject.TableTokenKey) []valueobject.TableTokenKey {
	switch key {
	case valueobject.UsersToken:
		return []valueobject.TableTokenKey{valueobject.DepartmentMembersToken, valueobject.TeamMembersToken, valueobject.TemplatesToken}
	case valueobject.DepartmentsToken:
		return []valueobject.TableTokenKey{valueobject.UsersToken, valueobject.DepartmentMembersToken, valueobject.DepartmentHierarchiesToken, valueobject.TeamsToken}
	case valueobject.DepartmentMembersToken:
		return []valueobject.TableTokenKey{valueobject.UsersToken, valueobject.DepartmentsToken}
	case valueobject.DepartmentHierarchiesToken:
		return []valueobject.TableTokenKey{valueobject.DepartmentsToken}
	case valueobject.TeamsToken:
		return []valueobject.TableTokenKey{valueobject.UsersToken, valueobject.TeamMembersToken, valueobject.DepartmentsToken}
	case valueobject.TeamMembersToken:
		return []valueobject.TableTokenKey{valueobject.UsersToken, valueobject.TeamsToken}
	case valueobject.RolesToken:
		return []valueobject.TableTokenKey{valueobject.UsersToken, valueobject.DepartmentMembersToken}
	case valueobject.TemplatesToken:
		return []valueobject.TableTokenKey{valueobject.TemplatesToken}
	default:
		return nil
	}
}
