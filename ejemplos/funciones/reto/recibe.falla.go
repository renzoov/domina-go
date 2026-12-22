package main

import "fmt"

func aplicar(n int, f func(int) int) int {
	return f(n)
}

func doble(n int) int { return n * 2 }

func main() {
	fmt.Println(aplicar(4, doble))
	fmt.Println(aplicar(4, doble(2)))
}
