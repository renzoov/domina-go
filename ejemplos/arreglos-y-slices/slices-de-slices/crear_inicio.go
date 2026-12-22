package main

import (
	"fmt"
	"strings"
)

func main() {
	tablero := make([][]string, 2)

	// Crea cada fila y llénala

	for _, fila := range tablero {
		fmt.Println(strings.Join(fila, " "))
	}
}
