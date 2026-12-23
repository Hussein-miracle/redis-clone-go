package ttl

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Hussein-miracle/redis-clone-go/store"
)

type TTLStore struct {
	data map[string]ttlEntry
	ttl time.Duration
}

type ttlEntry struct {
	value     string
	expiresAt time.Time
}

func NewStore(ttl time.Duration) *TTLStore {
	return &TTLStore{
		data: make(map[string]ttlEntry),
		ttl: ttl,
	}
}

func (t *TTLStore) Set(key, value string) error {
	key = strings.TrimSpace(key)

	if key == "" {
		return store.ErrorEmptyKey
	}

	now := time.Now()
	expiry := now.Add(t.ttl)

	t.data[key] = ttlEntry{
		value:     value,
		expiresAt: expiry,
	}

	return nil
}


func (t *TTLStore) Keys() []string {
	keys := make([]string,0,len(t.data))

	for k := range t.data {
		keys = append(keys, k)
	}

	slices.Sort(keys)
	return keys
}

func (t *TTLStore) Get(key string) (string,error) {
	if key == "" {
		return  "",store.ErrorEmptyKey
	}

	entry,ok := t.data[key]

	if !ok || time.Now().After(entry.expiresAt) {
		// lazy eviction
		delete(t.data,key)
		return "", fmt.Errorf("key %s does not exist",key)
	}

	return entry.value,nil
}


func (t *TTLStore) Delete(key string) {
	delete(t.data,key)
}



func (t *TTLStore) Len() int {
	return len(t.data)
}





func (s *TTLStore) Incr(key string) (int, error) {
	if key == "" {
		return 0, store.ErrorEmptyKey
	}

	// var mu sync.Mutex

	// mu.Lock()
	// defer mu.Unlock()
	// READ
	raw, ok := s.data[key]

	if !ok {
		return 0, fmt.Errorf("INCR %q: %w", key, store.ErrorKeyDoesNotExist)
	}

	value, err := strconv.Atoi(raw.value)

	if err != nil {
		return 0, fmt.Errorf("INCR %q: %w", key, err)
	}

	// MODIFY
	value += 1
	time.Sleep(time.Microsecond)
	
	// WRITE
	raw.value = strconv.Itoa(value)
	s.data[key] = raw

	return value, nil
}
