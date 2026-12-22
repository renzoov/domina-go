package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

var cargas atomic.Int64

func leer() string {
	cargas.Add(1)
	return "es"
}

var Config = leer // ← una sola vez

func main() {
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() { Config() })
	}
	wg.Wait()
	fmt.Println(Config(), cargas.Load())
}
