package main

import (
	"fmt"
	"strings"
	"unicode"
)

func main() {
	texto := strings.ToUpper("hola")
	n := strings.indexFunc(texto, unicode.IsUpper, true)
	fmt.Println(texto, n)
}
