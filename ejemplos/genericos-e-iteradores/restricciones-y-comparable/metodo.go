package main

import (
	"fmt"
	"strings"
)

func unir[T fmt.Stringer](lista []T) string {
	var partes []string
	for _, x := range lista {
		partes = append(partes, x.String())
	}
	return strings.Join(partes, " y ")
}

type Color int

func (c Color) String() string { return [...]string{"rojo", "azul"}[c] }

func main() {
	fmt.Println(unir([]Color{0, 1}))
}
