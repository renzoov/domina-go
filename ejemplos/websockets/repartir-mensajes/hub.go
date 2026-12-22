package main

import (
	"fmt"
	"sync"
)

type Hub struct {
	mu       sync.Mutex
	clientes map[chan string]bool
}

func NuevoHub() *Hub { return &Hub{clientes: map[chan string]bool{}} }

func (h *Hub) Entrar() (chan string, func()) {
	c := make(chan string, 16) // sitio para 16 mensajes pendientes
	h.mu.Lock()
	defer h.mu.Unlock()
	h.clientes[c] = true
	return c, func() { // para salir
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.clientes, c)
	}
}

func (h *Hub) Repartir(texto string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.clientes {
		c <- texto
	}
}

func main() {
	h := NuevoHub()
	ana, _ := h.Entrar()
	beto, salir := h.Entrar()
	h.Repartir("hola")
	salir()
	h.Repartir("¿sigues ahí, Beto?")
	fmt.Println("Ana tiene", len(ana), "y Beto", len(beto))
}
