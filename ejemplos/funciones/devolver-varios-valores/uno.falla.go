package main

import "fmt"

func partes(total int) (int, int) {
	return total / 2, total % 2
}

func main() {
	a, b := partes(7)
	fmt.Println(a, b)
	c := partes(9)
	fmt.Println(c)
}
