package main

import "fmt"

type Nodo struct {
	Valor int
	Sig   *Nodo
}

func main() {
	n := &Nodo{Valor: 1}
	fmt.Println(n.Valor)
	fmt.Println(n.Sig == nil)
	fmt.Println(n.Sig.Valor)
}
