package main

import "fmt"

func main() {
	precio := 40
	p := &precio

	*p = *p * 2
	fmt.Println(*p, precio)
}
