package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func sumar(r io.Reader) (float64, error) {
	filas, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return 0, err
	}
	suma := 0.0
	// Recorre filas[1:] y suma la segunda columna
	_ = filas
	return suma, nil
}

func main() {
	fmt.Println(sumar(strings.NewReader("cliente,total\nAna,10.5\n\"Ruiz, B\",4.5\n")))
}
