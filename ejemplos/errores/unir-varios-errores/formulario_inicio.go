package main

import (
	"errors"
	"fmt"
)

func validar(nombre string, edad int) error {
	if nombre == "" {
		return errors.New("falta el nombre")
	}
	if edad < 0 {
		return errors.New("edad negativa")
	}
	return nil
}

func main() {
	fmt.Println(validar("Ana", 31))
	fmt.Println(validar("", -1))
}
