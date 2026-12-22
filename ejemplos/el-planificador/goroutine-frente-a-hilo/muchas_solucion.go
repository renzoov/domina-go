package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func Contar(n int) int64 {
	var total atomic.Int64
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() { total.Add(1) })
	}
	wg.Wait()
	return total.Load()
}

func main() {
	fmt.Println(Contar(10_000))
}
