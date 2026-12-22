package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	sitio := make(chan struct{}, 2) // dos a la vez
	var wg sync.WaitGroup
	var dentro, maximo atomic.Int32
	for range 10 {
		wg.Go(func() {
			sitio <- struct{}{}
			defer func() { <-sitio }()
			if n := dentro.Add(1); n > maximo.Load() {
				maximo.Store(n)
			}
			time.Sleep(time.Millisecond)
			dentro.Add(-1)
		})
	}
	wg.Wait()
	fmt.Println("¿nunca más de 2?", maximo.Load() <= 2)
}
