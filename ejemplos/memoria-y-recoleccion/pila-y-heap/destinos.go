package main

import "fmt"

func suma(a, b int) int {
	r := a + b // solo la usa suma: pila
	return r
}

func nuevo() *int {
	n := 10 // la usará quien llame: heap
	return &n
}

func main() {
	p := nuevo()
	fmt.Println(suma(2, 3), *p)
}
