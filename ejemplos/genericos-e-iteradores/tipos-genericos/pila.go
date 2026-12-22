package main

import "fmt"

type Pila[T any] struct{ items []T }

func (p *Pila[T]) Poner(x T) { p.items = append(p.items, x) }

func main() {
	var p Pila[string]
	p.Poner("a")
	p.Poner("b")
	fmt.Println(len(p.items), p.items[1])
}
