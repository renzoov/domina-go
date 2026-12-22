package main

import "fmt"

func vacia[T any]() []T { return []T{} }

func largo[T any](l []T) int { return len(l) }

func main() {
	fmt.Println(largo([]int{1, 2}))
	fmt.Println(vacia[string]())
	fmt.Println(vacia())
}
