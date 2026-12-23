package main

import (
	"bufio"
	"errors"
)

var ErrProtocolo = errors.New("eso no es una orden de Redis")

const (
	maxPartes = 1024
	maxTexto  = 1 << 20 // 1 MB
)

// LeerOrden lee una orden, como «*2\r\n$3\r\nGET\r\n$1\r\na\r\n», y da sus partes: GET y a.
// Si la conexión se cierra entre dos órdenes, da io.EOF.
func LeerOrden(r *bufio.Reader) ([]string, error) {
	// Paso 1: escribe aquí
	return nil, ErrProtocolo
}
