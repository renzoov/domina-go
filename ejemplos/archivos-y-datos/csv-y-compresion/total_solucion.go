package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func sumar(r io.Reader) (float64, error) {
	filas, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return 0, err
	}
	suma := 0.0
	for _, f := range filas[1:] {
		n, err := strconv.ParseFloat(f[1], 64)
		if err != nil {
			return 0, err
		}
		suma += n
	}
	return suma, nil
}

func main() {
	fmt.Println(sumar(strings.NewReader("cliente,total\nAna,10.5\n\"Ruiz, B\",4.5\n")))
}
