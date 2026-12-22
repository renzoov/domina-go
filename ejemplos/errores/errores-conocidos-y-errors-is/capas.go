package main

import (
	"errors"
	"fmt"
)

var ErrVacio = errors.New("vacío")

func main() {
	err := fmt.Errorf("leer: %w", ErrVacio)
	fmt.Println(err == ErrVacio, errors.Is(err, ErrVacio))
}
