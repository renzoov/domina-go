package main

import (
	"fmt"
	"strconv"
)

func total(precio, cantidad string) (int, error) {
	p, err := strconv.Atoi(precio)
	if err != nil {
		return 0, err
	}
	c, err := strconv.Atoi(cantidad)
	if err != nil {
		return 0, err
	}
	return p * c, nil
}

func main() {
	fmt.Println(total("50", "3"))
	fmt.Println(total("50", "tres"))
}
