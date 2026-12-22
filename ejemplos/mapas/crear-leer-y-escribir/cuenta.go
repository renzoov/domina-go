package main

import "fmt"

func main() {
	m := map[string]int{"a": 1, "b": 2}
	m["c"] = 3
	m["a"] = 10
	fmt.Println(len(m), m["a"])
}
