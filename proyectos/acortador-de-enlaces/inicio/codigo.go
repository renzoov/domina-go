package main

import "errors"

// Sin 0, O, 1, l ni i: nadie los confunde al copiarlos a mano. Son 32.
const letras = "abcdefghjkmnpqrstuvwxyz23456789_"

var ErrDireccion = errors.New("la dirección debe empezar por http:// o https://")

// Codigo inventa seis letras al azar que nadie puede adivinar.
func Codigo() string {
	// Paso 1: escribe aquí
	return ""
}

// Validar comprueba una dirección larga y la devuelve sin espacios en las puntas.
func Validar(dir string) (string, error) {
	// Paso 1: escribe aquí
	return dir, nil
}
