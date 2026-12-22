package main

import (
	"errors"
	"fmt"
)

func Precio(n int, socio bool) (int, error) {
	if n <= 0 {
		return 0, errors.New("cantidad no válida")
	}
	if socio {
		return n * 9, nil
	}
	return n * 10, nil
}

func main() {
	fmt.Println(Precio(2, true))
	fmt.Println(Precio(2, false))
	fmt.Println(Precio(0, true))
}
