package main

import (
	"strings"
	"unicode"
)

// Limpiar pasa la palabra a minúsculas y le quita los signos de las puntas.
func Limpiar(palabra string) string {
	sobra := func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}
	return strings.ToLower(strings.TrimFunc(palabra, sobra))
}

// Palabras parte un texto en palabras limpias, sin las que quedan vacías.
func Palabras(texto string) []string {
	var lista []string
	for _, trozo := range strings.Fields(texto) {
		if p := Limpiar(trozo); p != "" {
			lista = append(lista, p)
		}
	}
	return lista
}
