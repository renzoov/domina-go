package main

import "fmt"

type P struct{ cola []string }

func Robar(ladron, victima *P) int {
	n := (len(victima.cola) + 1) / 2
	ladron.cola = append(ladron.cola, victima.cola[:n]...)
	victima.cola = victima.cola[n:]
	return n
}

func main() {
	lleno, libre := &P{[]string{"G1", "G2", "G3", "G4", "G5"}}, &P{}
	fmt.Println(Robar(libre, lleno), libre.cola, lleno.cola)
	fmt.Println(Robar(libre, &P{}))
}
