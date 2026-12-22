package main

import (
	"errors"
	"fmt"
)

func dividir(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("no se puede dividir entre cero")
	}
	return a / b, nil
}

func main() {
	r, err := dividir(10, 2)
	fmt.Println(r, err)

	r, err = dividir(10, 0)
	fmt.Println(r, err)
}
