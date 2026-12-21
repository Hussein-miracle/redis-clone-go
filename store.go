package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	_ "sort"
)

var ErrorKeyDoesNotExist error = errors.New("key does not exist")
var ErrorEmptyKey error = errors.New("key to check or access is empty, key is mandatory")
var ErrorMaxCapacityReached error = errors.New("max capacity reached")
type RedisStore struct {
	data map[string]string
	maxSize int
}

func NewStore(size int) *RedisStore {
	return &RedisStore{
		data: make(map[string]string),
		maxSize: size,
	}
}

func (s *RedisStore) Keys() []string {
	keys := make([]string,0,len(s.data))

	for k := range s.data {
		keys = append(keys, k)
	}

	slices.Sort(keys)
	return keys
}

func (s *RedisStore) Get(key string) (string, error) {

	if len(key) == 0 {
		return "",ErrorEmptyKey
	}

	value, ok := s.data[key]

	if !ok {
		return "",fmt.Errorf("key %s does not exist",key)
	}

	return value, nil
}

func (s *RedisStore) Set(key, value string) (error) {
	if key == "" {
		return ErrorEmptyKey
	}

	len := s.Len()

	_,exists := s.data[key]

	if len >= s.maxSize  && !exists {
		return fmt.Errorf("Set(%q); %w",key,ErrorMaxCapacityReached)
	}

	s.data[key] = value

	return  nil
}

func (s *RedisStore) Delete(key string) {
	delete(s.data, key)

}


func (s *RedisStore) Len() int {
	return len(s.data)
}



func (s *RedisStore) Rename(oldKey,newKey string) {
	s.data[newKey] = s.data[oldKey]
	delete(s.data,oldKey)
}

func (s *RedisStore) Pop(key string) (string,bool) {
	val,ok := s.data[key]
	delete(s.data,key)
	return val,ok
}


func (s *RedisStore) SetKeyWithEncryption(key,value string) (string,error)  {
	encoded := base64.StdEncoding.EncodeToString([]byte(value))

	if err := s.Set(key,encoded); err != nil {
		return "",err
	}

	return s.Get(key)
}