package main

import "fmt"

type Nodo struct {
	Valor int
	Sig   *Nodo
}

func sumar(n *Nodo) int {
	return n.Valor
}

func main() {
	lista := &Nodo{5, &Nodo{10, &Nodo{20, nil}}}
	fmt.Println(sumar(lista))
	fmt.Println(sumar(nil))
}
