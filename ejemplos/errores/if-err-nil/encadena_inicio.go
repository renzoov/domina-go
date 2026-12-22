package main

import (
	"fmt"
	"strconv"
)

func total(precio, cantidad string) (int, error) {
	p, _ := strconv.Atoi(precio)
	c, _ := strconv.Atoi(cantidad)
	return p * c, nil
}

func main() {
	fmt.Println(total("50", "3"))
	fmt.Println(total("50", "tres"))
}
