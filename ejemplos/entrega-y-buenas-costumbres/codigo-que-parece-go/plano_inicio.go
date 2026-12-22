package main

import (
	"errors"
	"fmt"
)

func Precio(n int, socio bool) (int, error) {
	if n > 0 {
		if socio {
			return n * 9, nil
		} else {
			return n * 10, nil
		}
	} else {
		return 0, errors.New("cantidad no válida")
	}
}

func main() {
	fmt.Println(Precio(2, true))
	fmt.Println(Precio(2, false))
	fmt.Println(Precio(0, true))
}
