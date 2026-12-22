package main

import "fmt"

func main() {
	a := 10
	b := 20
	p := &a
	fmt.Println(*p)
	*p = 11
	p = &b
	*p = 21
	fmt.Println(a, b)
}
