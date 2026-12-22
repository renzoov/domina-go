package main

import "fmt"

func numeros(yield func(int) bool) {
	for i := 1; ; i++ {
		fmt.Print("[", i, "]")
		if !yield(i) {
			return
		}
	}
}

func main() {
	for n := range numeros {
		if n == 3 {
			break
		}
	}
	fmt.Println()
}
