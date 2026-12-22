package main

import "fmt"

func main() {
	p := new(5)
	*p++
	fmt.Println(*p)
}
