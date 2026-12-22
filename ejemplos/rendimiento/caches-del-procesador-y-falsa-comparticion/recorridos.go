package main

import "fmt"

const n = 4

func main() {
	var m [n][n]int
	filas, columnas := 0, 0
	for i := range n {
		for j := range n {
			m[i][j] = i * j
			filas += m[i][j] // vecinos
		}
	}
	for j := range n {
		for i := range n {
			columnas += m[i][j] // saltos
		}
	}
	fmt.Println(filas, columnas)
}
