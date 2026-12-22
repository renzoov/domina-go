package main

import "fmt"

func main() {
	precio := 2.5
	cantidad := 4
	total := precio * float64(cantidad)
	var entero int = total
	fmt.Println(entero)
}
