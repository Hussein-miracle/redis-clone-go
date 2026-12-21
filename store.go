package main


import (
	"slices"
_	"sort"
)

type Store struct {
	data map[string]string
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]string),
	}
}

func (s *Store) Keys() []string {
	keys := make([]string,0,len(s.data))

	for k := range s.data {
		keys = append(keys, k)
	}

	slices.Sort(keys)
	return keys
}

func (s *Store) Get(key string) (string, bool) {
	value, ok := s.data[key]

	return value, ok
}

func (s *Store) Set(key, value string) {
	s.data[key] = value
}

func (s *Store) Delete(key string) {
	delete(s.data, key)

}


func (s *Store) Len() int {
	return len(s.data)
}



func (s *Store) Rename(oldKey,newKey string) {
	s.data[newKey] = s.data[oldKey]
	delete(s.data,oldKey)
}

func (s *Store) Pop(key string) (string,bool) {
	val,ok := s.data[key]
	delete(s.data,key)
	return val,ok
}