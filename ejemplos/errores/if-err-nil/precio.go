package main

import (
	"fmt"
	"strconv"
)

func precioFinal(precio, descuento string) (int, error) {
	p, err := strconv.Atoi(precio)
	if err != nil {
		return 0, err
	}
	d, err := strconv.Atoi(descuento)
	if err != nil {
		return 0, err
	}
	return p - p*d/100, nil
}

func main() {
	fmt.Println(precioFinal("200", "10"))
	fmt.Println(precioFinal("200", "diez"))
}
