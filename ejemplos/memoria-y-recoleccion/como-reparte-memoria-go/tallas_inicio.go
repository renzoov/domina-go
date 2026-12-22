package main

import "fmt"

var tallas = []int{8, 16, 24, 32, 48, 64, 80, 96, 112, 128}

func Talla(n int) int {
	return n
}

func main() {
	fmt.Println(Talla(1), Talla(8), Talla(33), Talla(100), Talla(500))
}
