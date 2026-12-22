package main

import "fmt"

func main() {
	a, b := 1, 2
	p := &a
	p = &b
	*p = 20
	fmt.Println(a, b)
}
