package cache_test

import (
	"fmt"
	"testing"

	"github.com/ralucas/advent-of-code/pkg/util/cache"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetMissingKey(t *testing.T) {
	lru := cache.NewLRUCache(2)

	value, err := lru.Get("missing")
	assert.ErrorIs(t, err, cache.ErrNotFound)
	assert.Nil(t, value)
}

func TestPutAndGet(t *testing.T) {
	lru := cache.NewLRUCache(2)

	require.NoError(t, lru.Put("answer", 42))

	assertValue(t, lru, "answer", 42)
}

func TestNilValueIsDistinctFromMissingKey(t *testing.T) {
	lru := cache.NewLRUCache(1)

	require.NoError(t, lru.Put("nil", nil))

	value, err := lru.Get("nil")
	require.NoError(t, err)
	assert.Nil(t, value)
	assertMissing(t, lru, "missing")
}

func TestGetPromotesKeyBeforeEviction(t *testing.T) {
	lru := cache.NewLRUCache(3)
	for _, entry := range []struct {
		key   string
		value string
	}{
		{key: "a", value: "alpha"},
		{key: "b", value: "bravo"},
		{key: "c", value: "charlie"},
	} {
		require.NoError(t, lru.Put(entry.key, entry.value))
	}

	assertValue(t, lru, "a", "alpha")
	require.NoError(t, lru.Put("d", "delta"))

	assertValue(t, lru, "a", "alpha")
	assertValue(t, lru, "c", "charlie")
	assertValue(t, lru, "d", "delta")
	assertMissing(t, lru, "b")
}

func TestPutExistingKeyReplacesValueAndPromotesIt(t *testing.T) {
	lru := cache.NewLRUCache(2)
	for _, entry := range []struct {
		key   string
		value string
	}{
		{key: "a", value: "old"},
		{key: "b", value: "bravo"},
	} {
		require.NoError(t, lru.Put(entry.key, entry.value))
	}

	require.NoError(t, lru.Put("a", "updated"))
	require.NoError(t, lru.Put("c", "charlie"))

	assertValue(t, lru, "a", "updated")
	assertValue(t, lru, "c", "charlie")
	assertMissing(t, lru, "b")
}

func TestCapacityOneEvictsPreviousEntry(t *testing.T) {
	lru := cache.NewLRUCache(1)
	require.NoError(t, lru.Put("first", 1))
	require.NoError(t, lru.Put("second", 2))

	assertMissing(t, lru, "first")
	assertValue(t, lru, "second", 2)
}

func TestMixedOperationsMatchLRUModel(t *testing.T) {
	operations := []cacheOperation{
		{kind: "put", key: "a", value: 1},
		{kind: "put", key: "b", value: 2},
		{kind: "put", key: "c", value: 3},
		{kind: "get", key: "a"},
		{kind: "put", key: "d", value: 4},
		{kind: "get", key: "missing"},
		{kind: "get", key: "c"},
		{kind: "put", key: "a", value: 10},
		{kind: "put", key: "d", value: 40},
		{kind: "put", key: "e", value: 5},
		{kind: "get", key: "b"},
		{kind: "put", key: "c", value: 30},
		{kind: "put", key: "f", value: 6},
		{kind: "get", key: "a"},
		{kind: "put", key: "a", value: 100},
		{kind: "put", key: "g", value: 7},
		{kind: "get", key: "e"},
		{kind: "get", key: "f"},
		{kind: "put", key: "h", value: 8},
		{kind: "put", key: "h", value: 80},
		{kind: "put", key: "i", value: 9},
		{kind: "get", key: "missing"},
		{kind: "get", key: "g"},
		{kind: "put", key: "j", value: 10},
		{kind: "get", key: "h"},
		{kind: "put", key: "k", value: 11},
		{kind: "put", key: "l", value: 12},
		{kind: "get", key: "i"},
		{kind: "put", key: "m", value: 13},
	}
	keys := []string{
		"a", "b", "c", "d", "e", "f", "g",
		"h", "i", "j", "k", "l", "m", "missing",
	}

	for _, capacity := range []int{1, 2, 3, 4} {
		t.Run(fmt.Sprintf("capacity_%d", capacity), func(t *testing.T) {
			lru := cache.NewLRUCache(capacity)
			model := newLRUModel(capacity)

			for i, operation := range operations {
				t.Run(fmt.Sprintf("operation_%02d_%s_%s", i, operation.kind, operation.key), func(t *testing.T) {
					switch operation.kind {
					case "put":
						require.NoError(t, lru.Put(operation.key, operation.value))
						model.put(operation.key, operation.value)
					case "get":
						want, wantErr := model.get(operation.key)
						got, err := lru.Get(operation.key)
						if wantErr {
							assert.ErrorIs(t, err, cache.ErrNotFound)
							assert.Nil(t, got)
						} else {
							require.NoError(t, err)
							assert.Equal(t, want, got)
						}
					default:
						t.Fatalf("unknown operation %q", operation.kind)
					}

					assertLRUContents(t, lru, model, keys)
				})
			}
		})
	}
}

type cacheOperation struct {
	kind  string
	key   string
	value any
}

type lruModel struct {
	capacity int
	values   map[string]any
	order    []string
}

func newLRUModel(capacity int) *lruModel {
	return &lruModel{
		capacity: capacity,
		values:   make(map[string]any),
	}
}

func (m *lruModel) put(key string, value any) {
	if _, exists := m.values[key]; exists {
		m.values[key] = value
		m.promote(key)
		return
	}
	if len(m.values) == m.capacity {
		evicted := m.order[len(m.order)-1]
		delete(m.values, evicted)
		m.order = m.order[:len(m.order)-1]
	}
	m.values[key] = value
	m.order = append([]string{key}, m.order...)
}

func (m *lruModel) get(key string) (any, bool) {
	value, exists := m.values[key]
	if exists {
		m.promote(key)
	}
	return value, !exists
}

func (m *lruModel) promote(key string) {
	for i, current := range m.order {
		if current == key {
			m.order = append(m.order[:i], m.order[i+1:]...)
			break
		}
	}
	m.order = append([]string{key}, m.order...)
}

func assertLRUContents(t *testing.T, lru *cache.LRUCache, model *lruModel, keys []string) {
	t.Helper()

	for _, key := range keys {
		want, exists := model.values[key]
		got, err := lru.Get(key)
		if !exists {
			assert.ErrorIs(t, err, cache.ErrNotFound, "Get(%q)", key)
			assert.Nil(t, got, "Get(%q)", key)
			continue
		}

		require.NoError(t, err, "Get(%q)", key)
		assert.Equal(t, want, got, "Get(%q)", key)
		model.promote(key)
	}

	assert.Equal(t, len(model.values), len(model.order), "reference model has one recency entry per key")
}

func assertValue(t *testing.T, lru *cache.LRUCache, key string, want any) {
	t.Helper()

	got, err := lru.Get(key)
	require.NoError(t, err, "Get(%q)", key)
	assert.Equal(t, want, got, "Get(%q)", key)
}

func assertMissing(t *testing.T, lru *cache.LRUCache, key string) {
	t.Helper()

	value, err := lru.Get(key)
	assert.ErrorIs(t, err, cache.ErrNotFound, "Get(%q)", key)
	assert.Nil(t, value, "Get(%q)", key)
}
