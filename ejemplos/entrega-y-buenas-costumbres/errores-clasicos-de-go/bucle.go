package main

import "fmt"

func abrir(n int) func() {
	fmt.Println("abro", n)
	return func() { fmt.Println("cierro", n) }
}

func main() {
	for i := range 2 {
		func() { // una función por vuelta
			defer abrir(i)()
			fmt.Println("uso", i)
		}()
	}
}
