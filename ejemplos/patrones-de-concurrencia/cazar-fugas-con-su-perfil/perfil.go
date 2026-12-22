package main

import (
	"fmt"
	"io"
	"runtime/pprof"
	"time"
)

func pedir() string {
	c := make(chan string)
	go func() {
		time.Sleep(2 * time.Millisecond)
		c <- "tarde" // aquí se queda atrapada
	}()
	select {
	case r := <-c:
		return r
	case <-time.After(time.Millisecond):
		return "me rindo"
	}
}

func main() {
	for range 3 {
		pedir()
	}
	time.Sleep(50 * time.Millisecond)
	p := pprof.Lookup("goroutineleak")
	p.WriteTo(io.Discard, 1) // buscar las fugas ocurre aquí
	fmt.Println("fugas:", p.Count())
}
