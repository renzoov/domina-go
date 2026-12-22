package main

import (
	"fmt"
	"strings"
)

func main() {
	var x any = "hola"

	if s, ok := x.(string); ok {
		fmt.Println(strings.ToUpper(s))
	}
	if _, ok := x.(int); !ok {
		fmt.Println("no es un int")
	}
}
