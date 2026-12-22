package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	var wg sync.WaitGroup
	n := 0
	for range 500 {
		wg.Go(func() {
			mu.Lock()
			defer mu.Unlock()
			n += 2
		})
	}
	wg.Wait()
	fmt.Println(n)
}
