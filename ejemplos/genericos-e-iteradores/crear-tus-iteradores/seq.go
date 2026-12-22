package main

import (
	"fmt"
	"iter"
	"slices"
)

func hasta(n int) iter.Seq[int] {
	return func(yield func(int) bool) {
		for i := range n {
			if !yield(i * i) {
				return
			}
		}
	}
}

func main() {
	fmt.Println(slices.Collect(hasta(4)))
}
