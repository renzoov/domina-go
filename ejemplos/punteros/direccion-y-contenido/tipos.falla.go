package main

import "fmt"

func main() {
	n := 5
	p := &n
	fmt.Println(*p + 1)
	fmt.Println(p + 1)
}
