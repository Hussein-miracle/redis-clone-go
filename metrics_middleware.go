package main

import (
	"fmt"
	"time"

	"github.com/Hussein-miracle/redis-clone-go/store"
)

type MetricsMiddleware struct {
	inner       store.StorageEngine
	getCalls    int
	setCalls    int
	lenCalls    int
	deleteCalls int

	getMisses int

	totalGetLatency time.Duration
	totalSetLatency time.Duration
}

func NewMetricsMiddleware(inner store.StorageEngine) *MetricsMiddleware {
	return &MetricsMiddleware{
		inner: inner,
	}
}

func (mm *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()

	v, e := mm.inner.Get(key)
	mm.getCalls += 1

	if e != nil {
		mm.getMisses++
	}

	duration := time.Since(start)

	mm.totalGetLatency += duration
	return v, e
}

func (mm *MetricsMiddleware) Set(key, value string) error {
	start := time.Now()

	err := mm.inner.Set(key, value)
	mm.setCalls += 1
	duration := time.Since(start)
	mm.totalSetLatency += duration
	return err
}

func (mm *MetricsMiddleware) Delete(key string) {
	mm.inner.Delete(key)
	mm.deleteCalls += 1
}

func (mm *MetricsMiddleware) Len() int {
	response := mm.inner.Len()
	mm.lenCalls += 1
	return response
}

func (mm *MetricsMiddleware) Keys() []string {
	return mm.inner.Keys()
}

func (mm *MetricsMiddleware) Report() {

	fmt.Printf("GET Calls: %d (missed %d) \n", mm.getCalls, mm.getMisses)
	fmt.Printf("SET Calls: %d \n", mm.setCalls)
	fmt.Printf("DEL Calls: %d \n", mm.deleteCalls)
	fmt.Printf("LEN Calls: %d \n", mm.lenCalls)

	if mm.getCalls > 0 {
		avg := mm.totalGetLatency / time.Duration(mm.getCalls)
		fmt.Printf("Avg GET Latency :%v \n", avg)
	}

	if mm.setCalls > 0 {
		avg := mm.totalSetLatency / time.Duration(mm.setCalls)
		fmt.Printf("Avg SET Latency :%v \n", avg)
	}
}
