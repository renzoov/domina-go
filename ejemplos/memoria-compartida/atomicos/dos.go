package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var n atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			n.Store(n.Load() + 1)
		})
	}
	wg.Wait()
	fmt.Println(n.Load() <= 100)
}
