package main

import (
	"fmt"
	"slices"
)

func alReves(s string) string {
	letras := []rune(s)
	slices.Reverse(letras)
	return string(letras)
}

func main() {
	fmt.Println(alReves("año"), alReves("ratón"))
}
