package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	var mu sync.Mutex
	total, ultimo := 0, 0
	for i := range 3 {
		wg.Go(func() {
			mu.Lock()
			total += i
			mu.Unlock()
			ultimo = i
		})
	}
	wg.Wait()
	fmt.Println(total, ultimo >= 0)
}
