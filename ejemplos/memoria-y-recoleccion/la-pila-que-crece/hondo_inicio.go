package main

import "fmt"

type Nodo struct {
	Valor int
	Sig   *Nodo
}

func Suma(n *Nodo) int {
	if n == nil {
		return 0
	}
	return n.Valor + Suma(n.Sig)
}

func main() {
	var l *Nodo
	for i := range 100_000 {
		l = &Nodo{i, l}
	}
	fmt.Println(Suma(l), Suma(nil))
}
