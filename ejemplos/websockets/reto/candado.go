package main

import (
	"fmt"
	"sync"
)

type Hub struct {
	mu       sync.Mutex
	clientes map[chan string]bool
}

func (h *Hub) Repartir(texto string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clientes {
		c <- texto
	}
}

func main() {
	h := &Hub{clientes: map[chan string]bool{make(chan string, 1): true}}
	h.Repartir("hola")
	fmt.Println("listo")
}
