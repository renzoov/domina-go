package main

import (
	"sync"
	"time"
)

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			mu.Lock()
			trabajar()
			mu.Unlock()
		})
	}
	wg.Wait()
}

func trabajar() { time.Sleep(10 * time.Millisecond) }
