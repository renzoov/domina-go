package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"strings"
)

func main() {
	texto := "nombre,nota\n\"Pérez, Ana\",18\nBeto,15\n"
	r := csv.NewReader(strings.NewReader(texto))
	for {
		fila, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Println("fila mala:", err)
			return
		}
		fmt.Printf("%q\n", fila)
	}
}
