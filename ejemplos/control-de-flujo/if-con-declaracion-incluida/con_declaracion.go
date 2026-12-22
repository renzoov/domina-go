package main

import (
	"fmt"
	"strconv"
)

func main() {
	texto := "42"
	if n, err := strconv.Atoi(texto); err != nil {
		fmt.Println("no es un número")
	} else if n > 40 {
		fmt.Println(n, "es grande")
	}
	fmt.Println("fin")
}
