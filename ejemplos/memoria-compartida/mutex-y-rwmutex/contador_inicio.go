package main

import (
	"fmt"
	"sync"
)

type Visitas struct {
	porPagina map[string]int
}

func NuevasVisitas() *Visitas { return &Visitas{porPagina: map[string]int{}} }

func (v *Visitas) Anotar(p string) { v.porPagina[p]++ }

func (v *Visitas) De(p string) int { return v.porPagina[p] }

func main() {
	v := NuevasVisitas()
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() { v.Anotar("/inicio") })
	}
	wg.Wait()
	fmt.Println(v.De("/inicio"))
}
