package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Hub struct {
	mu       sync.Mutex
	clientes map[string]chan string
	wg       sync.WaitGroup
	adioses  atomic.Int32
}

func (h *Hub) Entrar(nombre string) {
	c := make(chan string, 4)
	h.mu.Lock()
	h.clientes[nombre] = c
	h.mu.Unlock()
	h.wg.Go(func() {
		for range c {
		}
		h.adioses.Add(1) // aquí se enviaría el cierre 1001
	})
}

func (h *Hub) Cerrar() {
	h.mu.Lock()
	for n, c := range h.clientes {
		close(c)
		delete(h.clientes, n)
	}
	h.mu.Unlock()
	h.wg.Wait()
}

func main() {
	h := &Hub{clientes: map[string]chan string{}}
	h.Entrar("ana")
	h.Entrar("beto")
	h.Cerrar()
	fmt.Println(h.adioses.Load(), len(h.clientes))
}
