package main

import "fmt"

type Anillo struct {
	datos          [3]int
	n, entra, sale int
}

func (a *Anillo) Poner(v int) bool {
	if a.n == len(a.datos) {
		return false
	}
	a.datos[a.entra] = v
	a.entra = (a.entra + 1) % len(a.datos)
	a.n++
	return true
}

func (a *Anillo) Sacar() (int, bool) {
	if a.n == 0 {
		return 0, false
	}
	v := a.datos[a.sale]
	a.sale = (a.sale + 1) % len(a.datos)
	a.n--
	return v, true
}

func main() {
	var a Anillo
	fmt.Println(a.Poner(1), a.Poner(2), a.Poner(3), a.Poner(4))
	fmt.Println(a.Sacar())
	fmt.Println(a.Poner(4), a.datos)
	fmt.Println(a.Sacar())
}
