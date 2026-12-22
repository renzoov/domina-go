package main

import (
	"fmt"
	"runtime"
	"sync/atomic"
)

func main() {
	anterior := runtime.GOMAXPROCS(1) // un solo sitio
	defer runtime.GOMAXPROCS(anterior)

	var parar atomic.Bool
	go func() {
		parar.Store(true) // ¿llegará a correr?
	}()
	vueltas := 0
	for !parar.Load() { // no suelta el sitio nunca
		vueltas++
	}
	fmt.Println("la otra corrió:", vueltas > 0)
}
