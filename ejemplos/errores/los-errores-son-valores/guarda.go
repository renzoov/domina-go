package main

import (
	"fmt"
	"strconv"
)

func main() {
	_, err := strconv.Atoi("x1")
	fmt.Println(err != nil)
	fmt.Println("sigo aquí")
}
