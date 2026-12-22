package main

import (
	"fmt"
	"strings"
)

func main() {
	tablero := [][]string{
		{"X", "O", "X"},
		{"O", "X", "O"},
		{"O", "X", "X"},
	}
	tablero[0][1] = "-"
	for _, fila := range tablero {
		fmt.Println(strings.Join(fila, " "))
	}
}
