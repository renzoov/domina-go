package main

import "fmt"

func area(ancho, alto int) int {
	return ancho * alto
}

func main() {
	fmt.Println(area(4, 5))
	fmt.Println(area(10, 3))
}
