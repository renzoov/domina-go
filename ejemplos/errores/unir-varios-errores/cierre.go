package main

import (
	"errors"
	"fmt"
)

func guardar() (err error) {
	defer func() { err = errors.Join(err, cerrar()) }()
	return errors.New("disco lleno")
}

func cerrar() error { return errors.New("no se pudo cerrar") }

func main() {
	fmt.Println(guardar())
}
