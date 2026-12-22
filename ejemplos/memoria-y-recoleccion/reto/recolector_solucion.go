package main

import (
	"fmt"
	"maps"
	"slices"
)

type Heap struct {
	Raices   map[int]bool
	apunta   map[int][]int
	sig      int
	Objetivo int
	Pasadas  int
}

func NuevoHeap() *Heap {
	return &Heap{Raices: map[int]bool{}, apunta: map[int][]int{}, Objetivo: 4}
}

func (h *Heap) Nuevo(hijos ...int) int {
	if len(h.apunta) >= h.Objetivo {
		h.Recolectar()
	}
	h.sig++
	h.apunta[h.sig] = hijos
	return h.sig
}

func (h *Heap) Recolectar() {
	h.Pasadas++
	marcados := map[int]bool{}
	grises := slices.Collect(maps.Keys(h.Raices))
	for len(grises) > 0 {
		n := grises[0]
		grises = grises[1:]
		if !marcados[n] {
			marcados[n] = true
			grises = append(grises, h.apunta[n]...)
		}
	}
	maps.DeleteFunc(h.apunta, func(n int, _ []int) bool { return !marcados[n] })
	h.Objetivo = max(4, 2*len(h.apunta))
}

func (h *Heap) Vivos() []int { return slices.Sorted(maps.Keys(h.apunta)) }

func main() {
	h := NuevoHeap()
	a := h.Nuevo()
	b := h.Nuevo(a)
	h.Raices[b] = true
	h.Nuevo()
	h.Nuevo()
	fmt.Println(h.Vivos(), h.Pasadas)
	h.Nuevo()
	fmt.Println(h.Vivos(), h.Pasadas, h.Objetivo)
	delete(h.Raices, b)
	h.Recolectar()
	fmt.Println(h.Vivos(), h.Pasadas)
}
