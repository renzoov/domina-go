package main

import "fmt"

func fibonacci(yield func(int) bool) {
	a, b := 0, 1
	for {
		if !yield(a) {
			return
		}
		a, b = b, a+b
	}
}

func main() {
	for n := range fibonacci {
		if n > 50 {
			break
		}
		fmt.Print(n, " ")
	}
	fmt.Println()
}
