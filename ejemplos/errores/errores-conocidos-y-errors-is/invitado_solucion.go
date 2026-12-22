package main

import (
	"errors"
	"fmt"
)

var ErrNoExiste = errors.New("no existe")
var ErrRed = errors.New("sin red")

func buscar(id int) (string, error) {
	switch id {
	case 1:
		return "Ana", nil
	case 2:
		return "", fmt.Errorf("buscar %d: %w", id, ErrNoExiste)
	}
	return "", fmt.Errorf("buscar %d: %w", id, ErrRed)
}

func saludo(id int) string {
	nombre, err := buscar(id)
	if errors.Is(err, ErrNoExiste) {
		return "Hola, invitado"
	}
	if err != nil {
		return "inténtalo luego"
	}
	return "Hola, " + nombre
}

func main() {
	fmt.Println(saludo(1))
	fmt.Println(saludo(2))
	fmt.Println(saludo(3))
}
