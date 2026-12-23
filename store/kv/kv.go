package kv

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	// "time"

	"github.com/Hussein-miracle/redis-clone-go/store"
)


type KVStore struct {
	data map[string]string
	maxSize int
}

func NewStore(size int) *KVStore {
	return &KVStore{
		data: make(map[string]string),
		maxSize: size,
	}
}

func (s *KVStore) Keys() []string {
	keys := make([]string,0,len(s.data))

	for k := range s.data {
		keys = append(keys, k)
	}

	slices.Sort(keys)
	return keys
}

func (s *KVStore) Get(key string) (string, error) {

	if len(key) == 0 {
		return "",store.ErrorEmptyKey
	}

	value, ok := s.data[key]

	if !ok {
		return "",fmt.Errorf("key %s does not exist",key)
	}

	return value, nil
}

func (s *KVStore) Set(key, value string) (error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return store.ErrorEmptyKey
	}

	len := s.Len()


	_,exists := s.data[key]

	if len >= s.maxSize  && !exists {
		return fmt.Errorf("Set(%q); %w",key,store.ErrorMaxCapacityReached)
	}

	s.data[key] = value

	return  nil
}

func (s *KVStore) Clone() *KVStore {
	copy := map[string]string{}
	maps.Copy(copy, s.data)
	c := KVStore{
		data: copy,
		maxSize: s.maxSize,
	}
	return &c
}

func (s *KVStore) Len() int {
	return len(s.data)
}



func (s *KVStore) Rename(oldKey,newKey string) {
	s.data[newKey] = s.data[oldKey]
	delete(s.data,oldKey)
}

func (s *KVStore) Pop(key string) (string,bool) {
	val,ok := s.data[key]
	delete(s.data,key)
	return val,ok
}

func (s *KVStore) Delete(key string) {
	delete(s.data, key)
}







