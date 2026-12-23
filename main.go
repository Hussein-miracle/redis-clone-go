package main

import (
	"encoding/base64"
	"fmt"

	"github.com/Hussein-miracle/redis-clone-go/store"
	"github.com/Hussein-miracle/redis-clone-go/store/kv"
	// "github.com/Hussein-miracle/redis-clone-go/store/ttl"
)




func main() {

	s := kv.NewStore(0)

	s.Set("pageviews","0")

	const hits = 1000
	cmds := make([]Command,hits)

	for i := range cmds {
		cmds[i] = Command{Op: "INCR",Key: "pageviews"}
	}

	RestoreOnBoot(s,cmds)

	got,_ := s.Get("pageviews")

	fmt.Printf("expected: %d\n",hits)
	fmt.Printf("got: %s\n",got)
}

func PopulateDefaults(engine store.StorageEngine) error {
	defaults := map[string]string{
		"env":"development",
		"version":"0.0.1",
		"debug":"true",
	}

	for k,v := range defaults {
		if err := engine.Set(k,v); err != nil {
			return fmt.Errorf("Error populating defaults: %w",err)
		}
	}

	return nil
}

// func CreateKVStore(size int) store.StorageEngine {
// 	plain := kv.NewStore(size)
// 	logger := NewLoggerMiddleware(plain)
// 	metric := NewMetricsMiddleware(logger)
// 	return metric
// }

func SetKeyWithEncryption(s store.StorageEngine,key,value string) (string,error)  {
	encoded := base64.StdEncoding.EncodeToString([]byte(value))

	if err := s.Set(key,encoded); err != nil {
		return "",err
	}

	s.Len()
	s.Get("key")

	return s.Get(key)
}

