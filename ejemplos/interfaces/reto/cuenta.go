package main

import "fmt"

func main() {
	cosas := []any{1, "a", 2, nil, "b", 3.0}
	n := 0
	for _, c := range cosas {
		if _, ok := c.(int); ok {
			n++
		}
	}
	fmt.Println(n)
}
