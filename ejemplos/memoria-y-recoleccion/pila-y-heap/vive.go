package main

import "fmt"

func contador() *int {
	n := 10
	return &n
}

func main() {
	a, b := contador(), contador()
	*a++
	fmt.Println(*a, *b)
}
