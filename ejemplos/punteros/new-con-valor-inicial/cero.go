package main

import "fmt"

func main() {
	p := new(int)
	q := new("hola")
	fmt.Println(*p, *q)
}
