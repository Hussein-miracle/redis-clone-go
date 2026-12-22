package main

import (
	"log"
	"os"

	"github.com/Hussein-miracle/redis-clone-go/store"
)

type LoggerMiddleware struct {
	inner  store.StorageEngine
	logger *log.Logger
}

func NewLoggerMiddleware(inner store.StorageEngine) *LoggerMiddleware {
	return &LoggerMiddleware{
		inner:  inner,
		logger: log.New(os.Stdout, "[LOG]: ", log.Ltime|log.Lmicroseconds),
	}
}

func (lm *LoggerMiddleware) Get(key string) (string, error) {
	lm.logger.Printf("Get(%q)", key)
	v,e := lm.inner.Get(key)

	if e != nil {
		lm.logger.Printf("Get %q -> miss (%v)",key,e)
	}else {
		lm.logger.Printf("Get %q -> hit",key,)
	}

	return v,e
}

func (lm *LoggerMiddleware) Set(key, value string) error {
	lm.logger.Printf("Set(%q)", key)
	return lm.inner.Set(key, value)
}

func (lm *LoggerMiddleware) Delete(key string) {
	lm.logger.Printf("Delete(%q)", key)
	lm.inner.Delete(key)
}

func (lm *LoggerMiddleware) Len() int {
	response := lm.inner.Len()
	lm.logger.Printf("Len() %v",response)
	return response
}

func (lm *LoggerMiddleware) Keys() []string {
	response := lm.inner.Keys()
	lm.logger.Printf("Keys() %v",response)
	return response
}
