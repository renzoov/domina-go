package main

import (
	"errors"
	"fmt"
)

func Registrar(nombre string, edad int) (string, error) {
	if nombre == "" {
		return "", errors.New("falta el nombre")
	}
	if edad < 18 {
		return "", fmt.Errorf("%s es menor de edad", nombre)
	}
	return "bienvenida, " + nombre, nil
}

func main() {
	fmt.Println(Registrar("Ana", 30))
	fmt.Println(Registrar("Beto", 12))
}
