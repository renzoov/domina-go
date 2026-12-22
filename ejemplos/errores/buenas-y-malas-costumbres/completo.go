package main

import (
	"errors"
	"fmt"
	"strconv"
)

var ErrVacio = errors.New("texto vacío")

func leerEdad(s string) (int, error) {
	if s == "" {
		return 0, ErrVacio
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("leer edad %q: %w", s, err)
	}
	return n, nil
}

func main() {
	for _, s := range []string{"31", "", "x"} {
		n, err := leerEdad(s)
		switch {
		case errors.Is(err, ErrVacio):
			fmt.Println("uso 18 por defecto")
		case err != nil:
			fmt.Println("aviso:", err)
		default:
			fmt.Println("edad", n)
		}
	}
}
