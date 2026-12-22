package main

import (
	"fmt"
	"runtime"
	"time"
	"weak"
)

type Foto struct{ datos [1 << 20]byte }

func main() {
	f := &Foto{}
	p := weak.Make(f)
	runtime.AddCleanup(f, func(n string) {
		fmt.Println("limpiada:", n)
	}, "playa")

	fmt.Println("¿sigue?", p.Value() != nil)
	runtime.KeepAlive(f) // hasta aquí se usa

	runtime.GC()
	time.Sleep(20 * time.Millisecond)
	fmt.Println("¿sigue?", p.Value() != nil)
}
