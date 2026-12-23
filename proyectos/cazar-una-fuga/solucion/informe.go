package main

import (
	"fmt"
	"regexp"
	"strings"
)

var codigo = regexp.MustCompile(`^[A-Z]{3}-[0-9]{4}$`) // se prepara una sola vez

type Venta struct {
	Codigo string
	Precio int
}

// Informe escribe una línea por cada venta con un código como ABC-1234, y al final el total.
func Informe(ventas []Venta) string {
	var b strings.Builder
	total := 0
	for _, v := range ventas {
		if codigo.MatchString(v.Codigo) {
			fmt.Fprintf(&b, "%s %d\n", v.Codigo, v.Precio)
			total += v.Precio
		}
	}
	fmt.Fprintf(&b, "Total %d\n", total)
	return b.String()
}
