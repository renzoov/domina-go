package main

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrMensaje = errors.New("el mensaje está vacío o pasa de 500 letras")
	ErrNombre  = errors.New("ese nombre está vacío, es muy largo o ya está en la sala")
)

type Mensaje struct {
	De    string `json:"de"`
	Texto string `json:"texto"`
}

// Limpiar quita los espacios de las puntas y comprueba que queden entre 1 y 500 letras.
func Limpiar(texto string) (string, error) {
	texto = strings.TrimSpace(texto)
	if n := utf8.RuneCountInString(texto); n == 0 || n > 500 {
		return "", ErrMensaje
	}
	return texto, nil
}
