package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var visitas atomic.Int64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { visitas.Add(1) })
	}
	wg.Wait()
	fmt.Println(visitas.Load())
}
