package main

import "fmt"

func iguales[T comparable](a, b T) bool { return a == b }

func main() {
	fmt.Println(iguales(3, 3))
	fmt.Println(iguales("a", "b"))
	fmt.Println(iguales([]int{1}, []int{1}))
}
