package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	salida := make(chan struct{})
	var wg sync.WaitGroup
	var paradas atomic.Int32
	for range 5 {
		wg.Go(func() {
			<-salida
			paradas.Add(1)
		})
	}
	close(salida)
	wg.Wait()
	fmt.Println("pararon", paradas.Load())
}
