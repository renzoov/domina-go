package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var n atomic.Int64
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() { n.Add(3) })
	}
	wg.Wait()
	fmt.Println(n.Load())
}
