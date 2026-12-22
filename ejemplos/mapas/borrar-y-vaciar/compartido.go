package main

import "fmt"

func main() {
	a := map[string]int{"x": 1}
	b := a
	clear(a)
	fmt.Println(len(b))

	a = map[string]int{"y": 2}
	fmt.Println(len(a), len(b))
}
