package main

import "fmt"

func pares(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := 0; i < n; i += 2 {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for x := range pares(7) {
		fmt.Print(x, " ")
	}
	fmt.Println()
}
