package main

import (
	"crypto/rand"
	"errors"
	"net/url"
	"strings"
)

// Sin 0, O, 1, l ni i: nadie los confunde al copiarlos a mano. Son 32.
const letras = "abcdefghjkmnpqrstuvwxyz23456789_"

var ErrDireccion = errors.New("la dirección debe empezar por http:// o https://")

// Codigo inventa seis letras al azar que nadie puede adivinar.
func Codigo() string {
	azar := make([]byte, 6)
	rand.Read(azar) // nunca falla
	for i, b := range azar {
		azar[i] = letras[int(b)%len(letras)] // 256 es múltiplo de 32: todas salen igual
	}
	return string(azar)
}

// Validar comprueba una dirección larga y la devuelve sin espacios en las puntas.
func Validar(dir string) (string, error) {
	dir = strings.TrimSpace(dir)
	u, err := url.Parse(dir)
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" || len(dir) > 2000 {
		return "", ErrDireccion
	}
	return dir, nil
}
