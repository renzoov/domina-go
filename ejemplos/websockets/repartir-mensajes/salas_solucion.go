package main

import (
	"fmt"
	"sync"
)

type Hub struct {
	mu    sync.Mutex
	salas map[string]map[chan string]bool
}

func (h *Hub) Entrar(sala string) chan string {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := make(chan string, 8)
	if h.salas == nil {
		h.salas = map[string]map[chan string]bool{}
	}
	if h.salas[sala] == nil {
		h.salas[sala] = map[chan string]bool{}
	}
	h.salas[sala][c] = true
	return c
}

func (h *Hub) Publicar(sala, texto string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for c := range h.salas[sala] {
		c <- texto
	}
}

func main() {
	var h Hub
	ana, beto, caro := h.Entrar("go"), h.Entrar("go"), h.Entrar("cocina")
	h.Publicar("go", "¿alguien usa synctest?")
	fmt.Println(len(ana), len(beto), len(caro))
	if len(beto) > 0 {
		fmt.Println(<-beto)
	}
}
