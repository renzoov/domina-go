package main

import (
	"fmt"
	"strings"
)

// Palabras tan corrientes que no dicen de qué va un texto.
var comunes = []string{"a", "al", "de", "del", "el", "en", "la", "las", "los", "que", "un", "una", "y"}

// Informe dibuja las palabras más repetidas, como mucho «cuantas», con una barra cada una.
func Informe(texto string, cuantas int) string {
	cuenta := Contar(Palabras(texto))
	Quitar(cuenta, comunes)
	lista := Ordenar(cuenta)

	var lineas []string
	for _, p := range lista[:min(cuantas, len(lista))] {
		n := cuenta[p]
		lineas = append(lineas, fmt.Sprintf("%-10s %s %d", p, strings.Repeat("█", n), n))
	}
	return strings.Join(lineas, "\n")
}
