package main

import (
	"fmt"
	"unicode"
)

func main() {
	mayus, cifras := 0, 0
	for _, letra := range "Ñandú 27 Óscar" {
		if unicode.IsUpper(letra) {
			mayus++
		}
		if unicode.IsDigit(letra) {
			cifras++
		}
	}
	fmt.Println(mayus, "mayúsculas,", cifras, "cifras")
}
