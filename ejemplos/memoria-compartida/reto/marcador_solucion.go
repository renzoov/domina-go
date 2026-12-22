package main

import (
	"fmt"
	"maps"
	"slices"
	"sync"
)

type Marcador struct {
	mu    sync.Mutex
	votos map[string]int
}

func Nuevo() *Marcador { return &Marcador{votos: map[string]int{}} }

func (m *Marcador) Votar(a string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.votos[a]++
}

func (m *Marcador) Primero() (string, int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	mejor, max := "", 0
	for _, a := range slices.Sorted(maps.Keys(m.votos)) {
		if m.votos[a] > max {
			mejor, max = a, m.votos[a]
		}
	}
	return mejor, max
}

func main() {
	m := Nuevo()
	var wg sync.WaitGroup
	for i := range 900 {
		wg.Go(func() { m.Votar([]string{"caro", "ana", "beto"}[i%3]) })
	}
	wg.Wait()
	fmt.Println(m.Primero())
	m.Votar("caro")
	fmt.Println(m.Primero())
}
