package main

import (
	"fmt"
	"sync"
)

func main() {
	var mu sync.Mutex
	saldo := 100
	mu.Lock()
	listo := make(chan bool)
	go func() {
		mu.Lock()
		saldo += 50
		mu.Unlock()
		listo <- true
	}()
	saldo -= 30
	mu.Unlock()
	<-listo
	fmt.Println(saldo)
}
