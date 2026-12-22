package main

import (
	"fmt"
	"strconv"
)

func main() {
	numero, err := strconv.Atoi("doce")
	if err != nil {
		fmt.Println("No es un número:", err)
		return
	}
	fmt.Println(numero)
}
