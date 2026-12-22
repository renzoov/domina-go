package main

import (
	"errors"
	"fmt"
	"net/http"
)

var (
	ErrNoExiste   = errors.New("no existe")
	ErrDuplicado  = errors.New("ya existe")
	ErrSinPermiso = errors.New("sin permiso")
)

func estado(err error) int {
	switch {
	case errors.Is(err, ErrNoExiste):
		return http.StatusNotFound
	case errors.Is(err, ErrDuplicado):
		return http.StatusConflict
	case errors.Is(err, ErrSinPermiso):
		return http.StatusForbidden
	}
	return http.StatusInternalServerError
}

func main() {
	fmt.Println(estado(fmt.Errorf("libro 7: %w", ErrNoExiste)))
	fmt.Println(estado(ErrDuplicado), estado(ErrSinPermiso))
	fmt.Println(estado(errors.New("disco lleno")))
}
