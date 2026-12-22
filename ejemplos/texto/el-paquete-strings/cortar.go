package main

import (
	"fmt"
	"strings"
)

func main() {
	clave, valor, ok := strings.Cut("puerto=8080", "=")
	fmt.Println(clave, valor, ok)
	_, _, ok = strings.Cut("sin igual", "=")
	fmt.Println(ok)
}
