package main

import "fmt"

type Pila[T any] struct {
	items []T
}

func (p *Pila[T]) Poner(x T)  { p.items = append(p.items, x) }
func (p *Pila[T]) Largo() int { return len(p.items) }

func main() {
	numeros := Pila[int]{}
	numeros.Poner(10)
	numeros.Poner(20)

	textos := Pila[string]{}
	textos.Poner("hola")

	fmt.Println(numeros.Largo(), textos.Largo())
	fmt.Printf("%T %T\n", numeros, textos)
}
