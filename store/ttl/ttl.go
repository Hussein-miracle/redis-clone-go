package ttl

import (
	"fmt"
	"slices"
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

func NewTTLStore(ttl time.Duration) *TTLStore {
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



