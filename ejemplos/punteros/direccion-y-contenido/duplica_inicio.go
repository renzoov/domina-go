package main

import "fmt"

func main() {
	precio := 40
	p := &precio

	fmt.Println(*p, precio)
}
