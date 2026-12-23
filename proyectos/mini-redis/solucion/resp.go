package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

var ErrProtocolo = errors.New("eso no es una orden de Redis")

const (
	maxPartes = 1024
	maxTexto  = 1 << 20 // 1 MB
)

// LeerOrden lee una orden, como «*2\r\n$3\r\nGET\r\n$1\r\na\r\n», y da sus partes: GET y a.
// Si la conexión se cierra entre dos órdenes, da io.EOF.
func LeerOrden(r *bufio.Reader) ([]string, error) {
	// numero lee una línea como «$3» y da el 3
	numero := func(marca byte, tope int) (int, error) {
		linea, err := r.ReadSlice('\n') // como mucho, lo que cabe en el buffer
		if err != nil {
			if err == io.EOF && len(linea) > 0 {
				err = io.ErrUnexpectedEOF
			}
			return 0, err
		}
		texto, ok := strings.CutSuffix(string(linea), "\r\n")
		if !ok || texto == "" || texto[0] != marca {
			return 0, ErrProtocolo
		}
		n, err := strconv.Atoi(texto[1:])
		if err != nil || n < 0 || n > tope {
			return 0, ErrProtocolo
		}
		return n, nil
	}

	partes, err := numero('*', maxPartes)
	if err != nil {
		return nil, err
	}
	var orden []string
	for range partes {
		n, err := numero('$', maxTexto)
		if err == io.EOF {
			err = io.ErrUnexpectedEOF // se cortó a mitad de la orden
		}
		if err != nil {
			return nil, err
		}
		texto := make([]byte, n+2) // el texto y su \r\n
		if _, err := io.ReadFull(r, texto); err != nil {
			return nil, io.ErrUnexpectedEOF
		}
		if string(texto[n:]) != "\r\n" {
			return nil, ErrProtocolo
		}
		orden = append(orden, string(texto[:n]))
	}
	return orden, nil
}
