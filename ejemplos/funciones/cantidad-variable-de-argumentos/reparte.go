package main

import (
	"fmt"
	"strings"
)

func juntar(palabras ...string) string {
	return strings.Join(palabras, "-")
}

func main() {
	partes := []string{"2026", "12", "22"}
	fmt.Println(juntar(partes...))
	fmt.Println(juntar("a", "b"))
}
