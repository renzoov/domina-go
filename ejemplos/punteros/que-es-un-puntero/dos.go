package main

import "fmt"

func main() {
	n := 1
	a, b := &n, &n
	*a = 5
	*b = *b + 1
	fmt.Println(n)
}
