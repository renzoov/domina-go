package main

import (
	"fmt"
	"slices"
)

func main() {
	n := []int{5, 3}
	slices.Sort(n)
	append(n, 9)
	fmt.Println(n)
}
