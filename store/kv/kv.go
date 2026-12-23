package kv

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"sync"


	"github.com/Hussein-miracle/redis-clone-go/store"
)

type KVStore struct {
	mu sync.RWMutex
	data    map[string]string
	maxSize int
}

func NewStore(size int) *KVStore {
	return &KVStore{
		data:    make(map[string]string),
		maxSize: size,
	}
}

func (s *KVStore) Keys() []string {
	keys := make([]string, 0, len(s.data))
	s.mu.RLock()
	defer s.mu.RUnlock()
	for k := range s.data {
		keys = append(keys, k)
	}

	slices.Sort(keys)
	return keys
}

func (s *KVStore) Get(key string) (string, error) {

	if len(key) == 0 {
		return "", store.ErrorEmptyKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	value, ok := s.data[key]

	if !ok {
		return "", fmt.Errorf("key %s does not exist", key)
	}

	return value, nil
}

func (s *KVStore) Set(key, value string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return store.ErrorEmptyKey
	}

	len := s.Len()
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.data[key]

	if s.maxSize > 0 && len >= s.maxSize && !exists {
		return fmt.Errorf("Set(%q); %w", key, store.ErrorMaxCapacityReached)
	}

	s.data[key] = value

	return nil
}

func (s *KVStore) Clone() *KVStore {
	copy := map[string]string{}
	s.mu.RLock()
	defer s.mu.RUnlock()
	maps.Copy(copy, s.data)
	c := KVStore{
		data:    copy,
		maxSize: s.maxSize,
	}
	return &c
}

func (s *KVStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.data)
}

func (s *KVStore) Rename(oldKey, newKey string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[newKey] = s.data[oldKey]
	delete(s.data, oldKey)
}

func (s *KVStore) Pop(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val, ok := s.data[key]
	delete(s.data, key)
	return val, ok
}

func (s *KVStore) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

func (s *KVStore) Incr(key string) (int, error) {
	if key == "" {
		return 0, store.ErrorEmptyKey
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// READ
	raw, ok := s.data[key]

	if !ok {
		return 0, fmt.Errorf("INCR %q: %w", key, store.ErrorKeyDoesNotExist)
	}

	value, err := strconv.Atoi(raw)

	if err != nil {
		return 0, fmt.Errorf("INCR %q: %w", key, err)
	}

	// MODIFY
	value += 1

	// WRITE
	s.data[key] = strconv.Itoa(value)

	return value, nil
}
