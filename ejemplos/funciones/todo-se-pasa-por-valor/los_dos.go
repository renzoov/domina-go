package main

import "fmt"

func cambiar(arreglo [2]int, lista []int) {
	arreglo[0] = 99
	lista[0] = 99
}

func main() {
	a := [2]int{1, 2}
	l := []int{1, 2}
	cambiar(a, l)
	fmt.Println(a, l)
}
