package main

import (
	"fmt"
	"slices"
)

func main() {
	n := []int{4, 8, 15}
	fmt.Println(slices.Contains(n, 8), slices.Index(n, 99))
}
