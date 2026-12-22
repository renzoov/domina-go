package main

import "fmt"

type Nodo struct {
	Valor int
	Sig   *Nodo
}

func sumar(n *Nodo) int {
	total := 0
	for n != nil {
		total += n.Valor
		n = n.Sig
	}
	return total
}

func main() {
	lista := &Nodo{5, &Nodo{10, &Nodo{20, nil}}}
	fmt.Println(sumar(lista))
	fmt.Println(sumar(nil))
}
