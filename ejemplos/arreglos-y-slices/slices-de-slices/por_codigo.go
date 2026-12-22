package main

import "fmt"

func main() {
	filas, columnas := 2, 4
	tabla := make([][]int, filas)
	for f := range tabla {
		tabla[f] = make([]int, columnas)
		for c := range tabla[f] {
			tabla[f][c] = f*columnas + c
		}
	}
	fmt.Println(tabla)
}
