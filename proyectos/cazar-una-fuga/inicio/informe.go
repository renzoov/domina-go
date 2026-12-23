package main

import (
	"fmt"
	"regexp"
)

type Venta struct {
	Codigo string
	Precio int
}

// Informe escribe una línea por cada venta con un código como ABC-1234, y al final el total.
func Informe(ventas []Venta) string {
	texto, total := "", 0
	for _, v := range ventas {
		codigo := regexp.MustCompile(`^[A-Z]{3}-[0-9]{4}$`)
		if codigo.MatchString(v.Codigo) {
			texto += fmt.Sprintf("%s %d\n", v.Codigo, v.Precio)
			total += v.Precio
		}
	}
	return texto + fmt.Sprintf("Total %d\n", total)
}
