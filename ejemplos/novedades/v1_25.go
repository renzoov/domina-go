package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var n atomic.Int64
	trabajar := func() { n.Add(1) }
	//<
	var wg sync.WaitGroup
	for range 3 {
		wg.Go(trabajar)
	}
	wg.Wait()
	//>
	fmt.Println(n.Load())
}
