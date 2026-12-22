package main

import (
	"fmt"
	"sync"
)

type Marcador struct {
	votos map[string]int
}

func Nuevo() *Marcador { return &Marcador{votos: map[string]int{}} }

func (m *Marcador) Votar(a string) {
	m.votos[a]++
}

func (m *Marcador) Primero() (string, int) {
	return "", 0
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
