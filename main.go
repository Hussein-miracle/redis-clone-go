package main

import (
	"encoding/base64"
	"fmt"

	"github.com/Hussein-miracle/redis-clone-go/store"
	"github.com/Hussein-miracle/redis-clone-go/store/kv"
	// "github.com/Hussein-miracle/redis-clone-go/store/ttl"
)




func main() {


	cmds := []Command{
		{Op: "SET",Key: "env",Value: "production"},
		{Op: "SET",Key: "version",Value: "0.0.1"},
		{Op: "SET",Key: "debug",Value: "true"},
		{Op: "GET",Key: "env"},
		{Op: "SET",Key: "region",Value: "eu-west-1"},
		{Op: "GET",Key: "version"},
	}

	s := kv.NewStore(10)


	RestoreOnBoot(s,cmds)

	// kvStore := kv.NewStore(20)
	// PopulateDefaults(kvStore)
	// wg.Wait()

	fmt.Println("restored store size:",s.Len())
	fmt.Println("keys:",s.Keys())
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

