package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("42")
	fmt.Println(n, err)
	n, err = strconv.Atoi("hola")
	fmt.Println(n, err)
	fmt.Println("el programa sigue")
}
