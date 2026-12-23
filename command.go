package main

import (
	"log"
	"sync"
	// "time"

	"github.com/Hussein-miracle/redis-clone-go/store"
)

type Command struct {
	Op    string
	Value string
	Key   string
}

func dispatch(engine store.StorageEngine, cmd Command) {
	switch cmd.Op {
	case "SET":
		log.Printf("Set key %s", cmd.Key)
		engine.Set(cmd.Key, cmd.Value)
	case "GET":
		engine.Get(cmd.Key)
	case "INCR":
		engine.Incr(cmd.Key)
	default:
	}

	// wg.Done()
}

func RestoreOnBoot(s store.StorageEngine, commands []Command) {
	var waitGrp sync.WaitGroup

	for _, command := range commands {
		waitGrp.Go(func() {
			dispatch(s, command)
		})
	}

	waitGrp.Wait()
}
