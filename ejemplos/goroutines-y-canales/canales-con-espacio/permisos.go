package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	permisos := make(chan struct{}, 2)
	var wg sync.WaitGroup
	var enMarcha, maximo atomic.Int32
	for range 6 {
		wg.Go(func() {
			permisos <- struct{}{}
			if n := enMarcha.Add(1); n > maximo.Load() {
				maximo.Store(n)
			}
			time.Sleep(20 * time.Millisecond)
			enMarcha.Add(-1)
			<-permisos
		})
	}
	wg.Wait()
	fmt.Println("nunca más de 2:", maximo.Load() <= 2)
}
