package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	trabajos := make(chan int)
	var wg sync.WaitGroup
	var total atomic.Int64
	for range 3 {
		wg.Go(func() {
			for t := range trabajos {
				total.Add(int64(t * t))
			}
		})
	}
	for i := 1; i <= 4; i++ {
		trabajos <- i
	}
	close(trabajos)
	wg.Wait()
	fmt.Println(total.Load())
}
