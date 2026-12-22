package main

import (
	"encoding/base64"
	"fmt"
	// "time"
	"github.com/Hussein-miracle/redis-clone-go/store"
	"github.com/Hussein-miracle/redis-clone-go/store/kv"
	// "github.com/Hussein-miracle/redis-clone-go/store/ttl"
)




func main() {
	plain := kv.NewStore(20)
	logger := NewLoggerMiddleware(plain)
	metrics := NewMetricsMiddleware(logger)

	encrypted, err := SetKeyWithEncryption(metrics,"a", "hey can you see me")

	if err != nil {
		fmt.Println(err)
		return
	}


	fmt.Println(encrypted)

	metrics.Report()

	// ttlStore := ttl.NewTTLStore(time.Second * 2)

	// encryptedTTLValue, err := SetKeyWithEncryption(ttlStore,"b", "ttl encrypted msg")

	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }


	// fmt.Println(encryptedTTLValue)


}

func CreateKVStore(size int) store.StorageEngine {
	plain := kv.NewStore(size)
	logger := NewLoggerMiddleware(plain)
	metric := NewMetricsMiddleware(logger)
	return metric
}

func SetKeyWithEncryption(s store.StorageEngine,key,value string) (string,error)  {
	encoded := base64.StdEncoding.EncodeToString([]byte(value))

	if err := s.Set(key,encoded); err != nil {
		return "",err
	}

	s.Len()
	s.Get("key")

	return s.Get(key)
}