package main

import "fmt"

func bajar(n int) int {
	if n == 0 {
		return 0
	}
	return 1 + bajar(n-1)
}

func main() {
	// cien mil llamadas, una dentro de otra
	fmt.Println(bajar(100_000))
}
