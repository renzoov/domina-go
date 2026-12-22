package main

import (
	"cmp"
	"fmt"
)

func mayor[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	fmt.Println(mayor(3, 9), mayor(2.5, 1.5), mayor("ana", "beto"))
}
