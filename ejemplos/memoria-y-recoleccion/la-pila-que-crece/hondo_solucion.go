package main

import "fmt"

type Nodo struct {
	Valor int
	Sig   *Nodo
}

func Suma(n *Nodo) int {
	t := 0
	for ; n != nil; n = n.Sig {
		t += n.Valor
	}
	return t
}

func main() {
	var l *Nodo
	for i := range 100_000 {
		l = &Nodo{i, l}
	}
	fmt.Println(Suma(l), Suma(nil))
}
