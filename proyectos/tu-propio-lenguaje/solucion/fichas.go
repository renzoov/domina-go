package main

import (
	"fmt"
	"strings"
	"unicode"
)

// Los tipos de ficha que tiene tu lenguaje.
const (
	Numero = "número" // 42
	Texto  = "texto"  // "hola", ya sin comillas
	Nombre = "nombre" // x, sea, mientras
	Signo  = "signo"  // + - * / = == != < > <= >= { } ( )
	Fin    = "fin"    // no queda nada
)

// Ficha es un trozo del programa. La línea sirve para los errores.
type Ficha struct {
	Tipo, Texto string
	Linea       int
}

// Partir corta el programa en fichas. La última es siempre de tipo Fin.
func Partir(codigo string) ([]Ficha, error) {
	var fichas []Ficha
	letras, i, linea := []rune(codigo), 0, 1
	pon := func(tipo, texto string) { fichas = append(fichas, Ficha{tipo, texto, linea}) }
	// mientras avanza y junta todo lo que cumple la condición
	mientras := func(sirve func(rune) bool) string {
		desde := i
		for i < len(letras) && sirve(letras[i]) {
			i++
		}
		return string(letras[desde:i])
	}
	for i < len(letras) {
		r := letras[i]
		switch {
		case r == '\n':
			linea++
			i++
		case unicode.IsSpace(r):
			i++
		case unicode.IsDigit(r):
			pon(Numero, mientras(unicode.IsDigit))
		case unicode.IsLetter(r):
			pon(Nombre, mientras(unicode.IsLetter))
		case r == '"':
			i++
			t := mientras(func(r rune) bool { return r != '"' && r != '\n' })
			if i == len(letras) || letras[i] != '"' {
				return nil, fmt.Errorf("línea %d: faltan las comillas del final", linea)
			}
			i++
			pon(Texto, t)
		case strings.ContainsRune("=!<>", r) && i+1 < len(letras) && letras[i+1] == '=':
			pon(Signo, string(letras[i:i+2]))
			i += 2
		case strings.ContainsRune("+-*/=<>{}()", r):
			pon(Signo, string(r))
			i++
		default:
			return nil, fmt.Errorf("línea %d: no entiendo «%c»", linea, r)
		}
	}
	pon(Fin, "")
	return fichas, nil
}
