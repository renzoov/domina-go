package main

import (
	"errors"
	"fmt"
)

func main() {
	base := errors.New("sin red")
	a := fmt.Errorf("bajar foto: %w", base)
	b := fmt.Errorf("abrir perfil: %w", a)
	fmt.Println(b)
}
