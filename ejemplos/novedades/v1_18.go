package main

import (
	"cmp"
	"fmt"
)

// <
func Mayor[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

//>

func main() {
	fmt.Println(Mayor(3, 7), Mayor("ana", "leo"))
}
