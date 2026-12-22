package main

import (
	"errors"
	"fmt"
)

func validar(nombre string, edad int) error {
	//<
	var errs []error
	if nombre == "" {
		errs = append(errs, errors.New("falta el nombre"))
	}
	if edad < 0 {
		errs = append(errs, errors.New("edad negativa"))
	}
	return errors.Join(errs...) // todos
	//>
}

func main() { fmt.Println(validar("", -1)) }
