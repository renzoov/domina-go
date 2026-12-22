package main

import (
	"fmt"
	"runtime"
	"time"
)

func main() {
	var antes, luego runtime.MemStats
	runtime.ReadMemStats(&antes)

	parar := make(chan bool)
	const n = 10_000
	for range n {
		go func() { <-parar }() // esperan sin hacer nada
	}
	time.Sleep(50 * time.Millisecond)
	runtime.ReadMemStats(&luego)

	cada := (luego.StackInuse - antes.StackInuse) / n
	fmt.Println("goroutines:", runtime.NumGoroutine() >= n)
	fmt.Println("¿menos de 10 KB de pila cada una?", cada < 10_000)
	close(parar)
}
