package main

import "fmt"

func main() {
	a, b := 1, 2
	p, q := &a, &b
	*p = *q
	p = q
	*p = 9
	fmt.Println(a, b)
}
