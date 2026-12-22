package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed main.go
var fuente string

func main() {
	primera, _, _ := strings.Cut(fuente, "\n")
	fmt.Println("primera línea:", primera)
}
