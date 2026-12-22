package main

import "fmt"

type Pila[T any] struct{ items []T }

func (p *Pila[T]) Poner(x T) { p.items = append(p.items, x) }

func (p *Pila[T]) Sacar() (T, bool) {
	var cero T
	return cero, false
}

func main() {
	var p Pila[int]
	p.Poner(1)
	p.Poner(2)
	fmt.Println(p.Sacar())
	fmt.Println(p.Sacar())
	fmt.Println(p.Sacar())
}
