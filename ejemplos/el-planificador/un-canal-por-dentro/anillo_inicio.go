package main

import "fmt"

type Anillo struct {
	datos          [3]int
	n, entra, sale int
}

func (a *Anillo) Poner(v int) bool {
	return false
}

func (a *Anillo) Sacar() (int, bool) {
	return 0, false
}

func main() {
	var a Anillo
	fmt.Println(a.Poner(1), a.Poner(2), a.Poner(3), a.Poner(4))
	fmt.Println(a.Sacar())
	fmt.Println(a.Poner(4), a.datos)
	fmt.Println(a.Sacar())
}
