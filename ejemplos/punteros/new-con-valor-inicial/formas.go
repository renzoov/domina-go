package main

import "fmt"

func main() {
	a := new(int)
	b := new(3 * 4)
	c := new("texto")
	fmt.Println(*a, *b, *c)
	fmt.Printf("%T %T %T\n", a, b, c)
}
