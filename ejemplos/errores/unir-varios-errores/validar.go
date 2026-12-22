package main

import (
	"errors"
	"fmt"
	"strings"
)

func validar(clave string) error {
	var fallos []error
	if len(clave) < 8 {
		fallos = append(fallos, errors.New("muy corta"))
	}
	if !strings.ContainsAny(clave, "0123456789") {
		fallos = append(fallos, errors.New("sin números"))
	}
	return errors.Join(fallos...)
}

func main() {
	fmt.Println(validar("gato"))
	fmt.Println("---")
	fmt.Println(validar("gatos1234"))
}
