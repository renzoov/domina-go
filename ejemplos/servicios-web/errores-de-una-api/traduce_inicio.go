package main

import (
	"errors"
	"fmt"
)

var (
	ErrNoExiste   = errors.New("no existe")
	ErrDuplicado  = errors.New("ya existe")
	ErrSinPermiso = errors.New("sin permiso")
)

func estado(err error) int {
	return 0
}

func main() {
	fmt.Println(estado(fmt.Errorf("libro 7: %w", ErrNoExiste)))
	fmt.Println(estado(ErrDuplicado), estado(ErrSinPermiso))
	fmt.Println(estado(errors.New("disco lleno")))
}
