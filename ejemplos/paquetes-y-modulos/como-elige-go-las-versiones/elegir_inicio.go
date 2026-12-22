package main

import "fmt"

func elegir(pedidas [][3]int) [3]int {
	var elegida [3]int
	// Quédate con la más alta de las pedidas.
	// slices.Compare(a[:], b[:]) compara dos versiones.
	return elegida
}

func main() {
	fmt.Println(elegir([][3]int{{1, 2, 0}, {1, 10, 1}, {1, 9, 7}}))
}
