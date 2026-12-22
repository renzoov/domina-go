package main

import (
	"fmt"
	"iter"
	"slices"
)

func Filtrar[T any](s iter.Seq[T], sirve func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for x := range s {
			if sirve(x) && !yield(x) {
				return
			}
		}
	}
}

func main() {
	nums := slices.Values([]int{1, 8, 3, 10, 5})
	grandes := Filtrar(nums, func(n int) bool { return n > 4 })
	fmt.Println(slices.Collect(grandes))
}
