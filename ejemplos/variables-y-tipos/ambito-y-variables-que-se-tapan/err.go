package main

import (
	"fmt"
	"strconv"
)

func main() {
	numero := 0
	if true {
		numero, err := strconv.Atoi("42") // crea otro numero
		fmt.Println("dentro:", numero, err)
	}
	fmt.Println("fuera:", numero)
}
