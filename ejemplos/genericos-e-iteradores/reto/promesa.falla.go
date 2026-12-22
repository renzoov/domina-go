package main

import (
	"cmp"
	"fmt"
)

func maximo[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(maximo(1, 2))
	fmt.Println(maximo("a", "b"))
	fmt.Println(maximo(true, false))
}
