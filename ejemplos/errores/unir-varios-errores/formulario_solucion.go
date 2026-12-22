package main

import (
	"errors"
	"fmt"
)

func validar(nombre string, edad int) error {
	var err error
	if nombre == "" {
		err = errors.Join(err, errors.New("falta el nombre"))
	}
	if edad < 0 {
		err = errors.Join(err, errors.New("edad negativa"))
	}
	return err
}

func main() {
	fmt.Println(validar("Ana", 31))
	fmt.Println(validar("", -1))
}
