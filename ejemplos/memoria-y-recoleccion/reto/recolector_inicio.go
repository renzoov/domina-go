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
	h.sig++
	h.apunta[h.sig] = hijos
	return h.sig
}

func (h *Heap) Recolectar() {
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
