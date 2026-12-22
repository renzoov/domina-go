package main

import (
	"fmt"
	"slices"
)

func main() {
	frutas := []string{"pera", "uva", "kiwi"}

	fmt.Println(slices.Contains(frutas, "uva"))
	fmt.Println(slices.Index(frutas, "kiwi"))

	slices.Sort(frutas)
	fmt.Println(frutas)
	fmt.Println(slices.Equal(frutas, []string{"kiwi", "pera", "uva"}))
}
