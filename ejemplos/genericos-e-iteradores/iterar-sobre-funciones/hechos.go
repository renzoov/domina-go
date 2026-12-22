package main

import (
	"fmt"
	"slices"
	"strings"
)

func main() {
	for parte := range strings.SplitSeq("a-b-c", "-") {
		fmt.Print(parte, " ")
	}
	fmt.Println()
	for i, x := range slices.Backward([]string{"x", "y", "z"}) {
		fmt.Print(i, x, " ")
	}
	fmt.Println()
}
