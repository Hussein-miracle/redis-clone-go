package store

import "errors"

var ErrorKeyDoesNotExist error = errors.New("key does not exist")
var ErrorEmptyKey error = errors.New("key to check or access is empty, key is mandatory")
var ErrorMaxCapacityReached error = errors.New("max capacity reached")


type StorageEngine interface {
	Get(string) (string,error)
	Incr(string) (int, error)
	Set(key string, value string) error
	Keys() []string
	Len() int
	Delete(key string)
}
