package main

import "fmt"

func cuentaAtras(n int) func(func(int) bool) {
	return func(yield func(int) bool) {
		for i := n; i > 0; i-- {
			if !yield(i) {
				return
			}
		}
	}
}

func main() {
	for x := range cuentaAtras(5) {
		if x == 2 {
			break
		}
		fmt.Println(x)
	}
	fmt.Println("alto")
}
