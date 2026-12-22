package main

import (
	"fmt"
	"strings"
)

func main() {
	tablero := make([][]string, 2)

	for f := range tablero {
		tablero[f] = make([]string, 3)
		for c := range tablero[f] {
			tablero[f][c] = "."
		}
	}

	for _, fila := range tablero {
		fmt.Println(strings.Join(fila, " "))
	}
}
